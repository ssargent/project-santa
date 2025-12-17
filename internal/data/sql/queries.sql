-- name: GetFamily :one
SELECT id, name, COALESCE(notes, '') AS notes
FROM families
WHERE id = $1;

-- name: ListChildrenWithWishes :many
SELECT c.id,
       c.family_id,
       c.name,
       c.age,
       c.pant_size,
       c.shirt_size,
       c.shoe_size,
       c.favorite_color,
       c.notes,
       w.id AS wish_id,
       w.item AS wish_item,
       w.details AS wish_details
FROM children c
LEFT JOIN child_wishes w ON w.child_id = c.id
WHERE c.family_id = $1
ORDER BY c.id, w.id;

-- name: ListFamilyWishes :many
SELECT id, family_id, item, details
FROM family_wishes
WHERE family_id = $1
ORDER BY id;

-- name: ListAssignedMembers :many
SELECT m.id,
       m.first_name,
       m.last_name,
       m.email
FROM members m
INNER JOIN assignments a ON a.member_id = m.id
WHERE a.family_id = $1
ORDER BY m.last_name, m.first_name;

-- name: GetMember :one
SELECT id, first_name, last_name, email
FROM members
WHERE id = $1;

-- name: ListAssignedFamilies :many
SELECT f.id,
       f.name,
       f.notes
FROM families f
INNER JOIN assignments a ON a.family_id = f.id
WHERE a.member_id = $1
ORDER BY f.id;
