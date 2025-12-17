package data

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"project-santa/internal/data/sqlc"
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
	queries *sqlc.Queries
}

// NewPostgresStore constructs a Store backed by Postgres.
func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{queries: sqlc.New(pool)}
}

// GetFamilyDetail returns a full view of a family's wish list and assignees.
func (s *PostgresStore) GetFamilyDetail(ctx context.Context, familyID int64) (*types.FamilyDetail, error) {
	familyRow, err := s.queries.GetFamily(ctx, familyID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	childrenRows, err := s.queries.ListChildrenWithWishes(ctx, familyID)
	if err != nil {
		return nil, err
	}

	familyWishesRows, err := s.queries.ListFamilyWishes(ctx, familyID)
	if err != nil {
		return nil, err
	}

	memberRows, err := s.queries.ListAssignedMembers(ctx, familyID)
	if err != nil {
		return nil, err
	}

	children := map[int64]*types.ChildWithWishes{}
	for _, row := range childrenRows {
		child, exists := children[row.ID]
		if !exists {
			children[row.ID] = &types.ChildWithWishes{Child: types.Child{
				ID:            row.ID,
				FamilyID:      row.FamilyID,
				Name:          row.Name,
				Age:           row.Age,
				PantSize:      row.PantSize,
				ShirtSize:     row.ShirtSize,
				ShoeSize:      toString(row.ShoeSize),
				FavoriteColor: toString(row.FavoriteColor),
				Notes:         toString(row.Notes),
			}}
			child = children[row.ID]
		}

		if row.WishID.Valid {
			child.Wishes = append(child.Wishes, types.ChildWish{
				ID:      row.WishID.Int64,
				ChildID: row.ID,
				Item:    toString(row.WishItem),
				Details: toString(row.WishDetails),
			})
		}
	}

	var childList []types.ChildWithWishes
	for _, child := range children {
		childList = append(childList, *child)
	}

	var familyWishes []types.FamilyWish
	for _, wish := range familyWishesRows {
		familyWishes = append(familyWishes, types.FamilyWish{
			ID:       wish.ID,
			FamilyID: wish.FamilyID,
			Item:     wish.Item,
			Details:  toString(wish.Details),
		})
	}

	var members []types.Member
	for _, member := range memberRows {
		members = append(members, types.Member{
			ID:        member.ID,
			FirstName: member.FirstName,
			LastName:  member.LastName,
			Email:     member.Email,
		})
	}

	family := types.Family{ID: familyRow.ID, Name: familyRow.Name, Notes: familyRow.Notes}

	return &types.FamilyDetail{
		Family:          family,
		Children:        childList,
		FamilyWishes:    familyWishes,
		AssignedMembers: members,
	}, nil
}

// GetMemberAssignments lists all families a member is assigned to.
func (s *PostgresStore) GetMemberAssignments(ctx context.Context, memberID int64) (*types.MemberAssignments, error) {
	memberRow, err := s.queries.GetMember(ctx, memberID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	familyRows, err := s.queries.ListAssignedFamilies(ctx, memberID)
	if err != nil {
		return nil, err
	}

	var families []types.Family
	for _, family := range familyRows {
		families = append(families, types.Family{ID: family.ID, Name: family.Name, Notes: toString(family.Notes)})
	}

	return &types.MemberAssignments{
		Member: types.Member{
			ID:        memberRow.ID,
			FirstName: memberRow.FirstName,
			LastName:  memberRow.LastName,
			Email:     memberRow.Email,
		},
		Families: families,
	}, nil
}

func toString(value sql.NullString) string {
	if value.Valid {
		return value.String
	}
	return ""
}
