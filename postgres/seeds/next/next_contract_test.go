package next

import (
	"encoding/json"
	"sort"
	"strings"
	"testing"
)

// TestContractPermissionKeys fija las claves de permiso de la línea: las cuatro
// de anuncios, las dos de materiales (HU-02.1), las dos de evaluaciones del
// estudiante (HU-02.2), las tres de la AR-06.3 y ninguna más. El cruce con enum.AllPermissions de edugo-shared
// vive en edugo-dev-environment (este módulo no importa edugo-shared).
func TestContractPermissionKeys(t *testing.T) {
	want := []string{
		"academic.announcements.create",
		"academic.announcements.delete",
		"academic.announcements.read",
		"academic.announcements.update",
		"academic.my_teaching.read:own",
		"academic.my_wards_assessments.read:own",
		"academic.my_wards_attendance.read:own",
		"academic.my_wards_grades.read:own",
		"academic.my_wards_materials.download",
		"academic.my_wards_materials.read:own",
		"content.assessments.assign",
		"content.assessments.create",
		"content.assessments.delete",
		"content.assessments.publish",
		"content.assessments.read",
		"content.assessments.review",
		"content.assessments.update",
		"content.assessments_student.attempt",
		"content.assessments_student.read",
		"content.book_sections.create",
		"content.book_sections.delete",
		"content.book_sections.read",
		"content.book_sections.update",
		"content.books.create",
		"content.books.delete",
		"content.books.download",
		"content.books.read",
		"content.books.share",
		"content.books.update",
		"content.materials.assign",
		"content.materials.create",
		"content.materials.delete",
		"content.materials.download",
		"content.materials.read",
		"content.materials.update",
		"content.materials_student.download",
		"content.materials_student.read",
		"context.browse_units",
		"dashboard.view",
		"reports.stats.school",
	}
	want = append(want, schoolAdminUnitPermissionKeys...)
	want = append(want, schoolAdminPeriodPermissionKeys...)
	want = append(want, schoolAdminSubjectPermissionKeys...)
	want = append(want, schoolAdminMemberPermissionKeys...)
	want = append(want, PermSubjectOfferingsEnroll)
	want = append(want, schoolAdminAdmissionPermissionKeys()...)
	sort.Strings(want)
	var got []string
	for _, p := range BuildContract().Permissions {
		got = append(got, p.Name)
	}
	sort.Strings(got)
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("permission keys = %v, want %v", got, want)
	}
}

// TestScreensCarryWhatTheClientNeeds afirma que cada instancia trae en su
// slot_data lo que hoy suple el cliente. La toma (HU-02.2) va por la vía
// combinada y sin ruta base: sus rutas son las tres explícitas.
func TestScreensCarryWhatTheClientNeeds(t *testing.T) {
	basePath := map[string]string{
		ScreenAnnouncementsListKey:         AnnouncementsAPIBasePath,
		ScreenAnnouncementFormKey:          AnnouncementsAPIBasePath,
		ScreenMyMaterialsListKey:           MyMaterialsAPIBasePath,
		ScreenMaterialDetailKey:            MyMaterialsAPIBasePath,
		ScreenAssignedAssessmentsListKey:   AssignedAssessmentsAPIBasePath,
		ScreenAssessmentTakeKey:            "",
		ScreenAssessmentResultKey:          AttemptsAPIBasePath,
		ScreenAssessmentsManagementListKey: AssessmentsAPIBasePath,
		ScreenAssessmentReviewDashboardKey: AssessmentAttemptsAPIBasePath,
		ScreenAttemptReviewDetailKey:       "",
		ScreenWardGradesListKey:            WardGradesAPIBasePath,
		ScreenWardAttendanceListKey:        WardAttendanceAPIBasePath,
		ScreenWardAssessmentsListKey:       WardAssessmentsAPIBasePath,
		ScreenWardMaterialsListKey:         WardMaterialsAPIBasePath,
		ScreenAnnouncementDetailKey:        AnnouncementsAPIBasePath,
		ScreenGuardianDashboardKey:         "",
		ScreenWardMaterialDetailKey:        WardMaterialsAPIBasePath,
		ScreenWardAssessmentResultKey:      WardAssessmentsAPIBasePath,
		ScreenSchoolAdminDashboardKey:      "",
		ScreenUnitsListKey:                 UnitsAPIBasePath,
		ScreenUnitsFormKey:                 UnitsAPIBasePath,
		ScreenPeriodsListKey:               PeriodsAPIBasePath,
		ScreenPeriodFormKey:                PeriodsAPIBasePath,
		ScreenSubjectsListKey:              SubjectsAPIBasePath,
		ScreenSubjectFormKey:               SubjectsAPIBasePath,
		ScreenSubjectOfferingsListKey:      SubjectOfferingsChildAPIPath,
		ScreenSubjectOfferingFormKey:       SubjectOfferingsAPIBasePath,
		ScreenMembershipsListKey:           MembershipsAPIBasePath,
		ScreenMembershipsFormKey:           MembershipsAPIBasePath,
		ScreenOfferingRosterListKey:        OfferingEnrollmentsAPIPath,
		ScreenOfferingEnrollFormKey:        OfferingEnrollAPIPath,
		ScreenInvitationsListKey:           InvitationsAPIBasePath,
		ScreenInvitationFormKey:            InvitationsAPIBasePath,
		ScreenJoinRequestsListKey:          JoinRequestsPendingAPIBasePath,
		ScreenJoinRequestFormKey:           JoinRequestsAPIBasePath,
	}
	permission := map[string]string{
		ScreenAnnouncementsListKey:         PermAnnouncementsRead,
		ScreenAnnouncementFormKey:          PermAnnouncementsRead,
		ScreenMyMaterialsListKey:           PermMaterialsStudentRead,
		ScreenMaterialDetailKey:            PermMaterialsStudentRead,
		ScreenAssignedAssessmentsListKey:   PermAssessmentsStudentRead,
		ScreenAssessmentTakeKey:            PermAssessmentsStudentRead,
		ScreenAssessmentResultKey:          PermAssessmentsStudentRead,
		ScreenAssessmentsManagementListKey: PermAssessmentsRead,
		ScreenAssessmentReviewDashboardKey: PermAssessmentsReview,
		ScreenAttemptReviewDetailKey:       PermAssessmentsReview,
		ScreenWardGradesListKey:            PermMyWardsGradesReadOwn,
		ScreenWardAttendanceListKey:        PermMyWardsAttendanceReadOwn,
		ScreenWardAssessmentsListKey:       PermMyWardsAssessmentsReadOwn,
		ScreenWardMaterialsListKey:         PermMyWardsMaterialsReadOwn,
		ScreenAnnouncementDetailKey:        PermAnnouncementsRead,
		ScreenGuardianDashboardKey:         PermDashboardView,
		ScreenWardMaterialDetailKey:        PermMyWardsMaterialsReadOwn,
		ScreenWardAssessmentResultKey:      PermMyWardsAssessmentsReadOwn,
		ScreenSchoolAdminDashboardKey:      PermReportsStatsSchool,
		ScreenUnitsListKey:                 PermUnitsRead,
		ScreenUnitsFormKey:                 PermUnitsRead,
		ScreenPeriodsListKey:               PermPeriodsRead,
		ScreenPeriodFormKey:                PermPeriodsRead,
		ScreenSubjectsListKey:              PermSubjectsRead,
		ScreenSubjectFormKey:               PermSubjectsRead,
		ScreenSubjectOfferingsListKey:      PermSubjectOfferingsRead,
		ScreenSubjectOfferingFormKey:       PermSubjectOfferingsRead,
		ScreenMembershipsListKey:           PermMembershipsRead,
		ScreenMembershipsFormKey:           PermMembershipsRead,
		ScreenOfferingRosterListKey:        PermMembershipsRead,
		ScreenOfferingEnrollFormKey:        PermSubjectOfferingsEnroll,
		ScreenInvitationsListKey:           PermInvitationsRead,
		ScreenInvitationFormKey:            PermInvitationsRead,
		ScreenJoinRequestsListKey:          PermJoinRequestsRead,
		ScreenJoinRequestFormKey:           PermJoinRequestsRead,
	}
	rendering := map[string]string{
		ScreenAssessmentTakeKey:       RenderingCombined,
		ScreenAttemptReviewDetailKey:  RenderingCombined,
		ScreenGuardianDashboardKey:    RenderingCombined,
		ScreenSchoolAdminDashboardKey: RenderingCombined,
	}
	slots := map[string]map[string]any{}
	for _, s := range BuildContract().Screens {
		var slot map[string]any
		if err := json.Unmarshal(s.SlotData, &slot); err != nil {
			t.Fatalf("screen %q: slot_data: %v", s.ScreenKey, err)
		}
		slots[s.ScreenKey] = slot
		wantRendering := RenderingSDUI
		if r, ok := rendering[s.ScreenKey]; ok {
			wantRendering = r
		}
		if slot["rendering"] != wantRendering {
			t.Errorf("screen %q: rendering = %v, want %s", s.ScreenKey, slot["rendering"], wantRendering)
		}
		if got, _ := slot["api_base_path"].(string); got != basePath[s.ScreenKey] {
			t.Errorf("screen %q: api_base_path = %v", s.ScreenKey, slot["api_base_path"])
		}
		if slot["api_prefix"] == nil {
			t.Errorf("screen %q: no api_prefix", s.ScreenKey)
		}
		if s.RequiredPermission == nil || *s.RequiredPermission != permission[s.ScreenKey] {
			t.Errorf("screen %q: permission = %v", s.ScreenKey, s.RequiredPermission)
		}
	}
	if len(slots) != len(basePath) {
		t.Fatalf("screens = %d, want %d", len(slots), len(basePath))
	}

	list := slots[ScreenAnnouncementsListKey]
	pagination, _ := list["pagination"].(map[string]any)
	if pagination["page_param"] != "page" || pagination["size_param"] != "per_page" || pagination["size"] != float64(10) {
		t.Errorf("list pagination = %v", list["pagination"])
	}
	if list["items_key"] != "data" || list["total_key"] != "total" {
		t.Errorf("list items_key/total_key = %v/%v", list["items_key"], list["total_key"])
	}

	form := slots[ScreenAnnouncementFormKey]
	if form["item_path"] != "/{id}" {
		t.Errorf("form item_path = %v", form["item_path"])
	}
	if always, ok := form["always_send"].([]any); !ok || len(always) != 0 {
		t.Errorf("form always_send = %v, want []", form["always_send"])
	}

	// La lista del estudiante no pagina (propuesta 11) y lo dice.
	mine := slots[ScreenMyMaterialsListKey]
	if mine["pagination"] != "none" || mine["items_key"] != "materials" || mine["total_key"] != "total" || mine["api_prefix"] != "learning" {
		t.Errorf("my-materials-list = %v", mine)
	}

	// El detalle, entero en el seed (propuesta 1): título, secciones en su
	// orden y la sección de archivos con sus claves.
	detail := slots[ScreenMaterialDetailKey]
	if detail["item_path"] != "/{id}" || detail["title_key"] != "title" {
		t.Errorf("material-detail item_path/title_key = %v/%v", detail["item_path"], detail["title_key"])
	}
	sections, _ := detail["sections"].([]any)
	var keys []string
	for _, section := range sections {
		entry, _ := section.(map[string]any)
		keys = append(keys, entry["key"].(string))
	}
	if strings.Join(keys, ",") != "subject_name,description" {
		t.Errorf("material-detail sections = %v", keys)
	}
	files, _ := detail["files"].(map[string]any)
	for key, want := range map[string]string{
		"label": "Secciones", "items_key": "sections", "id_key": "id", "name_key": "name", "size_key": "file_size_bytes",
		"type_key": "media_type", "page_from_key": "page_from", "page_to_key": "page_to", "author_key": "author_name",
		"download_path": "/{id}/sections/{file_id}/download-url",
	} {
		if files[key] != want {
			t.Errorf("material-detail files.%s = %v, want %q", key, files[key], want)
		}
	}

	// La lista de evaluaciones (HU-02.2, decisión 5): filas anidadas, el id de
	// la fila por `row_id_key` y sin paginar.
	assigned := slots[ScreenAssignedAssessmentsListKey]
	if assigned["pagination"] != "none" || assigned["items_key"] != "assessments" || assigned["total_key"] != "total" ||
		assigned["row_id_key"] != "assessment.id" || assigned["api_prefix"] != "learning" {
		t.Errorf("assigned-assessments-list = %v", assigned)
	}
	columns, _ := assigned["columns"].([]any)
	var columnKeys []string
	for _, column := range columns {
		entry, _ := column.(map[string]any)
		columnKeys = append(columnKeys, entry["key"].(string))
	}
	if strings.Join(columnKeys, ",") != "assessment.title,assessment.subject_name,due_date" {
		t.Errorf("assigned-assessments-list columns = %v", columnKeys)
	}

	// La toma: las tres rutas de learning y los rótulos de la confirmación.
	take := slots[ScreenAssessmentTakeKey]
	for key, want := range map[string]string{
		"api_prefix": "learning", "start_path": AssessmentStartPath, "answer_path": AttemptAnswerPath,
		"submit_path": AttemptSubmitPath, "finish_label": "Finalizar", "cancel_label": "Cancelar",
	} {
		if take[key] != want {
			t.Errorf("assessment-take %s = %v, want %q", key, take[key], want)
		}
	}
	if take["confirm_text"] == nil || take["back_label"] == nil {
		t.Errorf("assessment-take without confirm_text/back_label: %v", take)
	}
}
