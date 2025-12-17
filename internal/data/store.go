package data

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"project-santa/internal/types"
)

var ErrNotFound = errors.New("record not found")

// Store defines the queries the HTTP layer depends on. It is implemented by the
// PostgresStore for production and lightweight fakes in tests.
type Store interface {
	GetFamilyDetail(ctx context.Context, familyID int64) (*types.FamilyDetail, error)
	GetMemberAssignments(ctx context.Context, memberID int64) (*types.MemberAssignments, error)
}

// PostgresStore implements Store backed by a pgx connection pool.
type PostgresStore struct {
	pool *pgxpool.Pool
}

// NewPostgresStore constructs a Store backed by Postgres.
func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{pool: pool}
}

// GetFamilyDetail returns a full view of a family's wish list and assignees.
func (s *PostgresStore) GetFamilyDetail(ctx context.Context, familyID int64) (*types.FamilyDetail, error) {
	family, err := s.fetchFamily(ctx, familyID)
	if err != nil {
		return nil, err
	}

	children, err := s.fetchChildrenWithWishes(ctx, familyID)
	if err != nil {
		return nil, err
	}

	familyWishes, err := s.fetchFamilyWishes(ctx, familyID)
	if err != nil {
		return nil, err
	}

	members, err := s.fetchAssignedMembers(ctx, familyID)
	if err != nil {
		return nil, err
	}

	return &types.FamilyDetail{
		Family:          *family,
		Children:        children,
		FamilyWishes:    familyWishes,
		AssignedMembers: members,
	}, nil
}

// GetMemberAssignments lists all families a member is assigned to.
func (s *PostgresStore) GetMemberAssignments(ctx context.Context, memberID int64) (*types.MemberAssignments, error) {
	member, err := s.fetchMember(ctx, memberID)
	if err != nil {
		return nil, err
	}

	families, err := s.fetchAssignedFamilies(ctx, memberID)
	if err != nil {
		return nil, err
	}

	return &types.MemberAssignments{
		Member:   *member,
		Families: families,
	}, nil
}

func (s *PostgresStore) fetchFamily(ctx context.Context, familyID int64) (*types.Family, error) {
	const query = `SELECT id, name, COALESCE(notes, '') FROM families WHERE id = $1`
	row := s.pool.QueryRow(ctx, query, familyID)

	var family types.Family
	if err := row.Scan(&family.ID, &family.Name, &family.Notes); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &family, nil
}

func (s *PostgresStore) fetchChildrenWithWishes(ctx context.Context, familyID int64) ([]types.ChildWithWishes, error) {
	const query = `
SELECT c.id, c.family_id, c.name, c.age, c.pant_size, c.shirt_size, c.shoe_size, c.favorite_color, COALESCE(c.notes, ''),
       w.id, w.item, COALESCE(w.details, '')
FROM children c
LEFT JOIN child_wishes w ON w.child_id = c.id
WHERE c.family_id = $1
ORDER BY c.id, w.id
`

	rows, err := s.pool.Query(ctx, query, familyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	childMap := make(map[int64]*types.ChildWithWishes)
	for rows.Next() {
		var child types.Child
		var wishID *int64
		var wishItem, wishDetails *string
		if err := rows.Scan(
			&child.ID,
			&child.FamilyID,
			&child.Name,
			&child.Age,
			&child.PantSize,
			&child.ShirtSize,
			&child.ShoeSize,
			&child.FavoriteColor,
			&child.Notes,
			&wishID,
			&wishItem,
			&wishDetails,
		); err != nil {
			return nil, err
		}

		cw, exists := childMap[child.ID]
		if !exists {
			childMap[child.ID] = &types.ChildWithWishes{Child: child, Wishes: []types.ChildWish{}}
			cw = childMap[child.ID]
		}

		if wishID != nil {
			cw.Wishes = append(cw.Wishes, types.ChildWish{
				ID:      *wishID,
				ChildID: child.ID,
				Item:    derefString(wishItem),
				Details: derefString(wishDetails),
			})
		}
	}

	var children []types.ChildWithWishes
	for _, c := range childMap {
		children = append(children, *c)
	}

	return children, rows.Err()
}

func (s *PostgresStore) fetchFamilyWishes(ctx context.Context, familyID int64) ([]types.FamilyWish, error) {
	const query = `SELECT id, family_id, item, COALESCE(details, '') FROM family_wishes WHERE family_id = $1 ORDER BY id`
	rows, err := s.pool.Query(ctx, query, familyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var wishes []types.FamilyWish
	for rows.Next() {
		var wish types.FamilyWish
		if err := rows.Scan(&wish.ID, &wish.FamilyID, &wish.Item, &wish.Details); err != nil {
			return nil, err
		}
		wishes = append(wishes, wish)
	}

	return wishes, rows.Err()
}

func (s *PostgresStore) fetchAssignedMembers(ctx context.Context, familyID int64) ([]types.Member, error) {
	const query = `
SELECT m.id, m.first_name, m.last_name, m.email
FROM members m
INNER JOIN assignments a ON a.member_id = m.id
WHERE a.family_id = $1
ORDER BY m.last_name, m.first_name
`
	rows, err := s.pool.Query(ctx, query, familyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var members []types.Member
	for rows.Next() {
		var member types.Member
		if err := rows.Scan(&member.ID, &member.FirstName, &member.LastName, &member.Email); err != nil {
			return nil, err
		}
		members = append(members, member)
	}

	return members, rows.Err()
}

func (s *PostgresStore) fetchMember(ctx context.Context, memberID int64) (*types.Member, error) {
	const query = `SELECT id, first_name, last_name, email FROM members WHERE id = $1`
	row := s.pool.QueryRow(ctx, query, memberID)

	var member types.Member
	if err := row.Scan(&member.ID, &member.FirstName, &member.LastName, &member.Email); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &member, nil
}

func (s *PostgresStore) fetchAssignedFamilies(ctx context.Context, memberID int64) ([]types.Family, error) {
	const query = `
SELECT f.id, f.name, COALESCE(f.notes, '')
FROM families f
INNER JOIN assignments a ON a.family_id = f.id
WHERE a.member_id = $1
ORDER BY f.id
`
	rows, err := s.pool.Query(ctx, query, memberID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var families []types.Family
	for rows.Next() {
		var family types.Family
		if err := rows.Scan(&family.ID, &family.Name, &family.Notes); err != nil {
			return nil, err
		}
		families = append(families, family)
	}

	return families, rows.Err()
}

func derefString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
