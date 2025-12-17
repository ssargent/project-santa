package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"project-santa/internal/data"
	"project-santa/internal/types"
)

type stubStore struct {
	families map[int64]*types.FamilyDetail
	members  map[int64]*types.MemberAssignments
}

func (s *stubStore) GetFamilyDetail(_ context.Context, familyID int64) (*types.FamilyDetail, error) {
	if detail, ok := s.families[familyID]; ok {
		return detail, nil
	}
	return nil, data.ErrNotFound
}

func (s *stubStore) GetMemberAssignments(_ context.Context, memberID int64) (*types.MemberAssignments, error) {
	if assignments, ok := s.members[memberID]; ok {
		return assignments, nil
	}
	return nil, data.ErrNotFound
}

func TestFamilyDetailHandler(t *testing.T) {
	store := &stubStore{
		families: map[int64]*types.FamilyDetail{
			1: {
				Family: types.Family{ID: 1, Name: "The Perezes"},
				Children: []types.ChildWithWishes{{
					Child:  types.Child{ID: 1, FamilyID: 1, Name: "Alicia", Age: 9, ShirtSize: "Youth M", PantSize: "8"},
					Wishes: []types.ChildWish{{ID: 1, ChildID: 1, Item: "New gi"}},
				}},
				FamilyWishes:    []types.FamilyWish{{ID: 1, FamilyID: 1, Item: "Grocery card"}},
				AssignedMembers: []types.Member{{ID: 5, FirstName: "Chris", LastName: "Kim"}},
			},
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/families/1", nil)
	rec := httptest.NewRecorder()

	Router(store).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 got %d", rec.Code)
	}

	var body types.FamilyDetail
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}

	if body.Family.ID != 1 || len(body.Children) != 1 || len(body.FamilyWishes) != 1 || len(body.AssignedMembers) != 1 {
		t.Fatalf("unexpected payload: %+v", body)
	}
}

func TestMemberAssignmentsHandler_NotFound(t *testing.T) {
	store := &stubStore{members: map[int64]*types.MemberAssignments{}}
	req := httptest.NewRequest(http.MethodGet, "/members/99/families", nil)
	rec := httptest.NewRecorder()

	Router(store).ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 got %d", rec.Code)
	}
}
