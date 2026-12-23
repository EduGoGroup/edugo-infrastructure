package next

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestAnnouncementDateIsThePublicationDate afirma que la lista y la lectura de
// un anuncio nombran la misma fecha: la de publicación, y la de creación para
// el que no la trae, que platform da por publicado (bug 0223).
func TestAnnouncementDateIsThePublicationDate(t *testing.T) {
	type field struct {
		Key         string `json:"key"`
		FallbackKey string `json:"fallback_key"`
	}
	var list struct {
		Columns []field `json:"columns"`
	}
	if err := json.Unmarshal([]byte(announcementsListSlotData), &list); err != nil {
		t.Fatalf("announcements-list slot_data: %v", err)
	}
	var detail struct {
		Sections []field `json:"sections"`
	}
	if err := json.Unmarshal([]byte(announcementDetailSlotData), &detail); err != nil {
		t.Fatalf("announcement-detail slot_data: %v", err)
	}
	want := field{Key: "published_at", FallbackKey: "created_at"}
	if len(list.Columns) != 2 || list.Columns[1] != want {
		t.Errorf("announcements-list columns = %+v, want the second to be %+v", list.Columns, want)
	}
	if len(detail.Sections) != 3 || detail.Sections[1] != want {
		t.Errorf("announcement-detail sections = %+v, want the second to be %+v", detail.Sections, want)
	}
}

// TestMaterialsListsDoNotCountFiles afirma que ninguna lista de materiales
// lleva `file_count`: la fila lo pintaba como un número sin rótulo (deuda 377).
func TestMaterialsListsDoNotCountFiles(t *testing.T) {
	for name, slot := range map[string]string{
		ScreenMyMaterialsListKey:   myMaterialsListSlotData,
		ScreenWardMaterialsListKey: wardMaterialsListSlotData,
	} {
		if strings.Contains(slot, "file_count") {
			t.Errorf("%s shows file_count", name)
		}
	}
}

// TestMathSubjectIsSpelledRight afirma que «Matemáticas» lleva su tilde en la
// materia y en el anuncio que la nombra (deuda 377).
func TestMathSubjectIsSpelledRight(t *testing.T) {
	world, err := json.Marshal(BuildWorld())
	if err != nil {
		t.Fatalf("marshal world: %v", err)
	}
	if strings.Contains(string(world), "Matematicas") {
		t.Error("the world still says «Matematicas»")
	}
}
