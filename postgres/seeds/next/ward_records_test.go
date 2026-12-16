package next

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
)

// TestGuardianWardMenuAndScreens fija los dos recursos bajo «Académico», los
// dos permisos `:own`, las dos pantallas SDUI totales del representante y que
// docente y estudiante no ganan ninguno de esos permisos.
func TestGuardianWardMenuAndScreens(t *testing.T) {
	c := BuildContract()
	if err := Validate(c, BuildWorld()); err != nil {
		t.Fatalf("Validate() = %v", err)
	}

	resources := map[string]entities.Resource{}
	for _, r := range c.Resources {
		resources[r.Key] = r
	}
	wantResources := []struct {
		id, key, displayName, icon string
		sortOrder                  int
	}{
		{ResourceMyWardsGradesID, ResourceMyWardsGradesKey, "Notas", "award", 1},
		{ResourceMyWardsAttendanceID, ResourceMyWardsAttendanceKey, "Asistencia", "check-square", 2},
	}
	for _, want := range wantResources {
		r, ok := resources[want.key]
		if !ok {
			t.Fatalf("missing resource %q", want.key)
		}
		if r.ID.String() != want.id ||
			r.DisplayName != want.displayName ||
			r.ParentID == nil || r.ParentID.String() != ResourceAcademicID ||
			r.Icon == nil || *r.Icon != want.icon ||
			r.SortOrder != want.sortOrder ||
			!r.IsMenuVisible || r.Scope != "unit" || !r.IsActive {
			t.Errorf("resource %q = %+v, want %+v", want.key, r, want)
		}
	}

	rsByRes := map[string][]entities.ResourceScreen{}
	for _, rs := range c.ResourceScreens {
		rsByRes[rs.ResourceKey] = append(rsByRes[rs.ResourceKey], rs)
	}
	for key, screenKey := range map[string]string{
		ResourceMyWardsGradesKey:     ScreenWardGradesListKey,
		ResourceMyWardsAttendanceKey: ScreenWardAttendanceListKey,
	} {
		list := rsByRes[key]
		if len(list) != 1 {
			t.Fatalf("resource_screens[%q] len = %d, want 1", key, len(list))
		}
		rs := list[0]
		if rs.ScreenKey != screenKey || rs.ScreenType != "list" || !rs.IsDefault || !rs.IsActive {
			t.Errorf("resource_screen[%q] = %+v", key, rs)
		}
	}

	screens := map[string]entities.ScreenInstance{}
	for _, s := range c.Screens {
		screens[s.ScreenKey] = s
	}

	gradesScreen, ok := screens[ScreenWardGradesListKey]
	if !ok {
		t.Fatalf("missing screen %q", ScreenWardGradesListKey)
	}
	if gradesScreen.TemplateID.String() != TemplateListReadID ||
		gradesScreen.Scope != "unit" ||
		gradesScreen.RequiredPermission == nil || *gradesScreen.RequiredPermission != PermMyWardsGradesReadOwn {
		t.Errorf("ward-grades-list = %+v", gradesScreen)
	}
	assertWardListSlotData(t, gradesScreen.SlotData, wantWardSlot{
		title: "Notas", apiBasePath: "/api/v1/me/wards/grades", itemsKey: "grades",
		emptyTitle: "Sin notas", emptyDesc: "Todavía no hay notas en esta aula.",
		columns: [][2]string{
			{"subject_name", "Materia"},
			{"grade_value", "Nota"},
			{"grade_letter", "Letra"},
			{"notes", "Comentario"},
			{"finalized_at", "Cerrada"},
		},
	})

	attScreen, ok := screens[ScreenWardAttendanceListKey]
	if !ok {
		t.Fatalf("missing screen %q", ScreenWardAttendanceListKey)
	}
	if attScreen.TemplateID.String() != TemplateListReadID ||
		attScreen.Scope != "unit" ||
		attScreen.RequiredPermission == nil || *attScreen.RequiredPermission != PermMyWardsAttendanceReadOwn {
		t.Errorf("ward-attendance-list = %+v", attScreen)
	}
	attSlot := assertWardListSlotData(t, attScreen.SlotData, wantWardSlot{
		title: "Asistencia", apiBasePath: "/api/v1/me/wards/attendance", itemsKey: "records",
		emptyTitle: "Sin asistencia", emptyDesc: "Todavía no hay asistencia registrada en esta aula.",
		columns: [][2]string{
			{"date", "Fecha"},
			{"status", "Estado"},
			{"notes", "Observación"},
		},
	})
	wantStatusLabels := map[string]string{
		"present": "Presente",
		"absent":  "Ausente",
		"late":    "Tarde",
		"excused": "Justificada",
		"remote":  "Remota",
	}
	for _, col := range attSlot.Columns {
		if col.Key != "status" {
			continue
		}
		if len(col.Labels) != len(wantStatusLabels) {
			t.Fatalf("status labels len = %d, want %d", len(col.Labels), len(wantStatusLabels))
		}
		for k, v := range wantStatusLabels {
			if col.Labels[k] != v {
				t.Errorf("status label[%q] = %q, want %q", k, col.Labels[k], v)
			}
		}
	}

	roleByID := map[string]string{}
	for _, r := range c.Roles {
		roleByID[r.ID.String()] = r.Name
	}
	for _, g := range c.Grants {
		role := roleByID[g.RoleID.String()]
		if (role == RoleTeacher || role == RoleStudent) &&
			(g.Pattern == PermMyWardsGradesReadOwn || g.Pattern == PermMyWardsAttendanceReadOwn) {
			t.Errorf("role %q must not receive %q", role, g.Pattern)
		}
	}
}

type wantWardSlot struct {
	title, apiBasePath, itemsKey, emptyTitle, emptyDesc string
	columns                                             [][2]string
}

type parsedWardSlot struct {
	Rendering   string `json:"rendering"`
	Title       string `json:"title"`
	PageTitle   string `json:"page_title"`
	APIPrefix   string `json:"api_prefix"`
	APIBasePath string `json:"api_base_path"`
	Pagination  struct {
		PageParam string `json:"page_param"`
		SizeParam string `json:"size_param"`
		Size      int    `json:"size"`
	} `json:"pagination"`
	ItemsKey        string `json:"items_key"`
	TotalKey        string `json:"total_key"`
	EmptyStateTitle string `json:"empty_state_title"`
	EmptyStateDesc  string `json:"empty_state_description"`
	Columns         []struct {
		Key    string            `json:"key"`
		Label  string            `json:"label"`
		Labels map[string]string `json:"labels"`
	} `json:"columns"`
}

func assertWardListSlotData(t *testing.T, raw json.RawMessage, want wantWardSlot) parsedWardSlot {
	t.Helper()
	var slot parsedWardSlot
	if err := json.Unmarshal(raw, &slot); err != nil {
		t.Fatalf("slot_data: %v", err)
	}
	if slot.Rendering != RenderingSDUI || slot.Title != want.title || slot.PageTitle != want.title ||
		slot.APIPrefix != "academic" || slot.APIBasePath != want.apiBasePath ||
		slot.Pagination.PageParam != "page" || slot.Pagination.SizeParam != "limit" || slot.Pagination.Size != 20 ||
		slot.ItemsKey != want.itemsKey || slot.TotalKey != "total" ||
		slot.EmptyStateTitle != want.emptyTitle || slot.EmptyStateDesc != want.emptyDesc {
		t.Errorf("slot_data = %+v, want %+v", slot, want)
	}
	if len(slot.Columns) != len(want.columns) {
		t.Fatalf("columns len = %d, want %d", len(slot.Columns), len(want.columns))
	}
	for i, c := range want.columns {
		if slot.Columns[i].Key != c[0] || slot.Columns[i].Label != c[1] {
			t.Errorf("column[%d] = %+v, want %v", i, slot.Columns[i], c)
		}
	}
	return slot
}

// TestWardRecordsWorld fija la materia y oferta de la Academia, las seis
// inscripciones (manteniendo w.Enrollments[0] para Sofía), las cuatro notas y
// las diez asistencias contra la tabla de la §2.
func TestWardRecordsWorld(t *testing.T) {
	w := BuildWorld()

	var engSubject *entities.Subject
	for i := range w.Subjects {
		if w.Subjects[i].ID.String() == SubjectEnglishA2ID {
			engSubject = &w.Subjects[i]
		}
	}
	if engSubject == nil || engSubject.Name != "English Basics A2" ||
		engSubject.Code == nil || *engSubject.Code != "ENG-A2" ||
		engSubject.SchoolID.String() != SchoolAcademyID || !engSubject.IsActive {
		t.Fatalf("English subject = %+v", engSubject)
	}

	var engOffering *entities.SubjectOffering
	for i := range w.Offerings {
		if w.Offerings[i].ID.String() == OfferingEnglishA2ID {
			engOffering = &w.Offerings[i]
		}
	}
	if engOffering == nil || engOffering.SchoolID.String() != SchoolAcademyID ||
		engOffering.SubjectID.String() != SubjectEnglishA2ID ||
		engOffering.AcademicUnitID.String() != UnitClassMondayID ||
		engOffering.PeriodID.String() != PeriodAcademyID ||
		engOffering.TeacherMembershipID == nil || engOffering.TeacherMembershipID.String() != MembershipTeacherClassMondayID {
		t.Fatalf("English offering = %+v", engOffering)
	}

	if len(w.Enrollments) != 6 {
		t.Fatalf("len(w.Enrollments) = %d, want 6", len(w.Enrollments))
	}
	if w.Enrollments[0].OfferingID.String() != OfferingMathID || w.Enrollments[0].StudentMembershipID.String() != MembershipStudentFifthAID {
		t.Errorf("w.Enrollments[0] moved: %+v", w.Enrollments[0])
	}
	wantEnrollments := [][2]string{
		{OfferingMathID, MembershipCarlosFifthAID},
		{OfferingEnglishA2ID, MembershipCarlosClassMondayID},
		{OfferingMathID, MembershipDiegoFifthAID},
	}
	for i, want := range wantEnrollments {
		got := w.Enrollments[3+i]
		if got.OfferingID.String() != want[0] || got.StudentMembershipID.String() != want[1] {
			t.Errorf("w.Enrollments[%d] = (%s, %s), want %v", 3+i, got.OfferingID, got.StudentMembershipID, want)
		}
	}

	if len(w.Grades) != 4 {
		t.Fatalf("len(w.Grades) = %d, want 4", len(w.Grades))
	}
	finalizedAt := utc(2026, time.March, 20, 10)
	wantGrades := []struct {
		id, membershipID, subjectID, periodID string
		value                                 float64
		letter, notes                         string
		finalized                             bool
	}{
		{GradeSofiaIgnacioID, MembershipStudentFifthAID, SubjectMathID, PeriodSanIgnacioID, 6.0, "B+", "Progreso constante", true},
		{GradeCarlosIgnacioID, MembershipCarlosFifthAID, SubjectMathID, PeriodSanIgnacioID, 6.5, "B+", "Buen rendimiento", true},
		{GradeCarlosAcademyID, MembershipCarlosClassMondayID, SubjectEnglishA2ID, PeriodAcademyID, 5.2, "B", "Buen avance oral", false},
		{GradeDiegoIgnacioID, MembershipDiegoFifthAID, SubjectMathID, PeriodSanIgnacioID, 5.0, "C+", "Debe mejorar", false},
	}
	gradesByID := map[string]entities.Grade{}
	for _, g := range w.Grades {
		gradesByID[g.ID.String()] = g
	}
	for _, want := range wantGrades {
		g, ok := gradesByID[want.id]
		if !ok {
			t.Fatalf("missing grade %s", want.id)
		}
		if g.MembershipID.String() != want.membershipID || g.SubjectID.String() != want.subjectID ||
			g.PeriodID.String() != want.periodID ||
			g.GradeValue == nil || *g.GradeValue != want.value ||
			g.GradeLetter == nil || *g.GradeLetter != want.letter ||
			g.Notes == nil || *g.Notes != want.notes {
			t.Errorf("grade %s = %+v, want %+v", want.id, g, want)
		}
		if want.finalized && (g.FinalizedAt == nil || !g.FinalizedAt.Equal(finalizedAt)) {
			t.Errorf("grade %s FinalizedAt = %v, want %v", want.id, g.FinalizedAt, finalizedAt)
		}
		if !want.finalized && g.FinalizedAt != nil {
			t.Errorf("grade %s FinalizedAt = %v, want nil", want.id, g.FinalizedAt)
		}
	}

	if len(w.Attendance) != 10 {
		t.Fatalf("len(w.Attendance) = %d, want 10", len(w.Attendance))
	}
	wantAtt := []struct {
		id, membershipID, subjectID, date, status string
	}{
		{AttendanceSofiaIgnacioDay1ID, MembershipStudentFifthAID, SubjectMathID, "2026-03-17", "present"},
		{AttendanceSofiaIgnacioDay2ID, MembershipStudentFifthAID, SubjectMathID, "2026-03-18", "present"},
		{AttendanceSofiaIgnacioDay3ID, MembershipStudentFifthAID, SubjectMathID, "2026-03-19", "late"},
		{AttendanceCarlosIgnacioDay1ID, MembershipCarlosFifthAID, SubjectMathID, "2026-03-17", "present"},
		{AttendanceCarlosIgnacioDay2ID, MembershipCarlosFifthAID, SubjectMathID, "2026-03-18", "late"},
		{AttendanceCarlosIgnacioDay3ID, MembershipCarlosFifthAID, SubjectMathID, "2026-03-19", "present"},
		{AttendanceCarlosAcademyDay1ID, MembershipCarlosClassMondayID, SubjectEnglishA2ID, "2026-03-16", "present"},
		{AttendanceCarlosAcademyDay2ID, MembershipCarlosClassMondayID, SubjectEnglishA2ID, "2026-03-23", "absent"},
		{AttendanceDiegoIgnacioDay1ID, MembershipDiegoFifthAID, SubjectMathID, "2026-03-17", "present"},
		{AttendanceDiegoIgnacioDay2ID, MembershipDiegoFifthAID, SubjectMathID, "2026-03-18", "present"},
	}
	attByID := map[string]entities.Attendance{}
	for _, a := range w.Attendance {
		attByID[a.ID.String()] = a
	}
	for _, want := range wantAtt {
		a, ok := attByID[want.id]
		if !ok {
			t.Fatalf("missing attendance %s", want.id)
		}
		if a.MembershipID.String() != want.membershipID ||
			a.SubjectID == nil || a.SubjectID.String() != want.subjectID ||
			a.Date.UTC().Format("2006-01-02") != want.date ||
			a.Status != want.status {
			t.Errorf("attendance %s = %+v, want %+v", want.id, a, want)
		}
	}
}

// TestValidateWardRecordsRedCases afirma los casos rojos de validateWardRecords,
// incluido el hallazgo 7 (nota de Carlos en Ciencias sin inscripción, caso c).
func TestValidateWardRecordsRedCases(t *testing.T) {
	scienceSubjectID := "dd000000-0000-0000-0000-000000000002"
	extraGradeID := "a0000000-0000-0000-0000-000000000002"
	extraAttID := "ef000000-0000-0000-0000-000000000099"

	cases := []struct {
		name   string
		mutate func(*World)
		wantID string
	}{
		{
			name: "carlos science grade without enrollment (hallazgo 7)",
			mutate: func(w *World) {
				w.Subjects = append(w.Subjects, entities.Subject{
					ID: id(scienceSubjectID), SchoolID: id(SchoolSanIgnacioID), Name: "Ciencias Naturales", IsActive: true,
				})
				w.Grades = append(w.Grades, entities.Grade{
					ID: id(extraGradeID), MembershipID: id(MembershipCarlosFifthAID),
					SubjectID: id(scienceSubjectID), PeriodID: id(PeriodSanIgnacioID),
					GradeValue: ptr(5.8), GradeLetter: ptr("B"), Source: "manual",
				})
			},
			wantID: extraGradeID,
		},
		{
			name: "duplicate grade for same membership subject and period",
			mutate: func(w *World) {
				w.Grades = append(w.Grades, entities.Grade{
					ID: id(extraGradeID), MembershipID: id(MembershipCarlosFifthAID),
					SubjectID: id(SubjectMathID), PeriodID: id(PeriodSanIgnacioID),
					GradeValue: ptr(6.0), GradeLetter: ptr("B"), Source: "manual",
				})
			},
			wantID: extraGradeID,
		},
		{
			name: "attendance without enrollment in unit",
			mutate: func(w *World) {
				w.Subjects = append(w.Subjects, entities.Subject{
					ID: id(scienceSubjectID), SchoolID: id(SchoolSanIgnacioID), Name: "Ciencias Naturales", IsActive: true,
				})
				w.Attendance = append(w.Attendance, entities.Attendance{
					ID: id(extraAttID), MembershipID: id(MembershipCarlosFifthAID),
					SubjectID: ptr(id(scienceSubjectID)), Date: utc(2026, time.March, 20, 0),
					Status: "present", RecordedBy: id(TeacherUserID),
				})
			},
			wantID: extraAttID,
		},
		{
			name: "duplicate attendance for same membership subject and date",
			mutate: func(w *World) {
				w.Attendance = append(w.Attendance, entities.Attendance{
					ID: id(extraAttID), MembershipID: id(MembershipCarlosFifthAID),
					SubjectID: ptr(id(SubjectMathID)), Date: utc(2026, time.March, 17, 0),
					Status: "present", RecordedBy: id(TeacherUserID),
				})
			},
			wantID: extraAttID,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, w := BuildContract(), BuildWorld()
			tc.mutate(&w)
			err := Validate(c, w)
			if err == nil {
				t.Fatalf("Validate passed, want an error containing %q", tc.wantID)
			}
			msg := fmt.Sprintf("%v", err)
			if !strings.Contains(msg, tc.wantID) {
				t.Errorf("Validate error = %q, want it to contain %q", msg, tc.wantID)
			}
			t.Logf("rojo, como debe: %v", err)
		})
	}
}
