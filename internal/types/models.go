package types

// Family represents a family we are supporting for the holidays.
type Family struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Notes string `json:"notes,omitempty"`
}

// FamilyWish is a wish requested by the entire family.
type FamilyWish struct {
	ID       int64  `json:"id"`
	FamilyID int64  `json:"family_id"`
	Item     string `json:"item"`
	Details  string `json:"details,omitempty"`
}

// Child captures data for an individual child within a family.
type Child struct {
	ID            int64  `json:"id"`
	FamilyID      int64  `json:"family_id"`
	Name          string `json:"name"`
	Age           int32  `json:"age"`
	PantSize      string `json:"pant_size"`
	ShirtSize     string `json:"shirt_size"`
	ShoeSize      string `json:"shoe_size,omitempty"`
	FavoriteColor string `json:"favorite_color,omitempty"`
	Notes         string `json:"notes,omitempty"`
}

// ChildWish represents a single item a child would like for the holidays.
type ChildWish struct {
	ID      int64  `json:"id"`
	ChildID int64  `json:"child_id"`
	Item    string `json:"item"`
	Details string `json:"details,omitempty"`
}

// Member is a person in the academy who may be assigned to support a family.
type Member struct {
	ID        int64  `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
}

// ChildWithWishes combines a child with their wish list.
type ChildWithWishes struct {
	Child  Child       `json:"child"`
	Wishes []ChildWish `json:"wishes"`
}

// FamilyDetail is the rich representation of a family's wish list and assignees.
type FamilyDetail struct {
	Family          Family            `json:"family"`
	Children        []ChildWithWishes `json:"children"`
	FamilyWishes    []FamilyWish      `json:"family_wishes"`
	AssignedMembers []Member          `json:"assigned_members"`
}

// MemberAssignments lists all families a member is assigned to.
type MemberAssignments struct {
	Member   Member   `json:"member"`
	Families []Family `json:"families"`
}
