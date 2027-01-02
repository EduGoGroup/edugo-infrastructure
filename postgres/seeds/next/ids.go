package next

import (
	"fmt"

	"github.com/google/uuid"
)

// Ids del contrato: rango propio del paquete, 5eed00DD-…, partido por dominio.
// No coinciden con los de system/ a propósito: la línea nueva no hereda nada.
const (
	RoleSuperAdminID  = "5eed0001-0000-0000-0000-000000000001"
	RoleTeacherID     = "5eed0001-0000-0000-0000-000000000002"
	RoleStudentID     = "5eed0001-0000-0000-0000-000000000003"
	RoleGuardianID    = "5eed0001-0000-0000-0000-000000000004"
	RoleSchoolAdminID = "5eed0001-0000-0000-0000-000000000005"

	ResourceAcademicID      = "5eed0002-0000-0000-0000-000000000001"
	ResourceAnnouncementsID = "5eed0002-0000-0000-0000-000000000002"
	ResourceContentID       = "5eed0002-0000-0000-0000-000000000003"
	ResourceMaterialsID     = "5eed0002-0000-0000-0000-000000000004"

	ResourceAssessmentsStudentID = "5eed0002-0000-0000-0000-000000000005"
	ResourceAssessmentsID        = "5eed0002-0000-0000-0000-000000000006"
	ResourceMyWardsGradesID      = "5eed0002-0000-0000-0000-000000000007"
	ResourceMyWardsAttendanceID  = "5eed0002-0000-0000-0000-000000000008"
	ResourceMyWardsAssessmentsID = "5eed0002-0000-0000-0000-000000000009"
	ResourceMyWardsMaterialsID   = "5eed0002-0000-0000-0000-000000000010"
	ResourceDashboardID          = "5eed0002-0000-0000-0000-000000000011"
	ResourceReportsID            = "5eed0002-0000-0000-0000-000000000012"
	ResourceContextID            = "5eed0002-0000-0000-0000-000000000013"
	ResourceUnitsID              = "5eed0002-0000-0000-0000-000000000014"
	ResourcePeriodsID            = "5eed0002-0000-0000-0000-000000000015"
	ResourceSubjectsID           = "5eed0002-0000-0000-0000-000000000016"
	ResourceSubjectOfferingsID   = "5eed0002-0000-0000-0000-000000000017"
	ResourceMembershipsID        = "5eed0002-0000-0000-0000-000000000018"
	ResourceInvitationsID        = "5eed0002-0000-0000-0000-000000000019"
	ResourceJoinRequestsID       = "5eed0002-0000-0000-0000-000000000020"
	ResourceMaterialsStudentID   = "5eed0002-0000-0000-0000-000000000021"
	ResourceMyTeachingID         = "5eed0002-0000-0000-0000-000000000022"
	ResourceBooksID              = "5eed0002-0000-0000-0000-000000000023"
	ResourceBookSectionsID       = "5eed0002-0000-0000-0000-000000000024"

	PermAnnouncementsReadID   = "5eed0003-0000-0000-0000-000000000001"
	PermAnnouncementsCreateID = "5eed0003-0000-0000-0000-000000000002"
	PermAnnouncementsUpdateID = "5eed0003-0000-0000-0000-000000000003"
	PermAnnouncementsDeleteID = "5eed0003-0000-0000-0000-000000000004"
	PermMaterialsReadID       = "5eed0003-0000-0000-0000-000000000005"
	PermMaterialsDownloadID   = "5eed0003-0000-0000-0000-000000000006"

	PermAssessmentsStudentReadID    = "5eed0003-0000-0000-0000-000000000007"
	PermAssessmentsStudentAttemptID = "5eed0003-0000-0000-0000-000000000008"
	PermAssessmentsReadID           = "5eed0003-0000-0000-0000-000000000009"
	PermAssessmentsReviewID         = "5eed0003-0000-0000-0000-000000000010"
	PermAssessmentsCreateID         = "5eed0003-0000-0000-0000-000000000011"
	PermMyWardsGradesReadOwnID      = "5eed0003-0000-0000-0000-000000000012"
	PermMyWardsAttendanceReadOwnID  = "5eed0003-0000-0000-0000-000000000013"
	PermMyWardsAssessmentsReadOwnID = "5eed0003-0000-0000-0000-000000000014"
	PermMyWardsMaterialsReadOwnID   = "5eed0003-0000-0000-0000-000000000015"
	PermDashboardViewID             = "5eed0003-0000-0000-0000-000000000016"
	PermMyWardsMaterialsDownloadID  = "5eed0003-0000-0000-0000-000000000017"
	PermReportsStatsSchoolID        = "5eed0003-0000-0000-0000-000000000018"
	PermContextBrowseUnitsID        = "5eed0003-0000-0000-0000-000000000019"
	PermUnitsReadID                 = "5eed0003-0000-0000-0000-000000000020"
	PermUnitsCreateID               = "5eed0003-0000-0000-0000-000000000021"
	PermUnitsUpdateID               = "5eed0003-0000-0000-0000-000000000022"
	PermUnitsDeleteID               = "5eed0003-0000-0000-0000-000000000023"
	PermPeriodsReadID               = "5eed0003-0000-0000-0000-000000000024"
	PermPeriodsCreateID             = "5eed0003-0000-0000-0000-000000000025"
	PermPeriodsUpdateID             = "5eed0003-0000-0000-0000-000000000026"
	PermPeriodsActivateID           = "5eed0003-0000-0000-0000-000000000027"
	PermSubjectsReadID              = "5eed0003-0000-0000-0000-000000000028"
	PermSubjectsCreateID            = "5eed0003-0000-0000-0000-000000000029"
	PermSubjectsUpdateID            = "5eed0003-0000-0000-0000-000000000030"
	PermSubjectOfferingsReadID      = "5eed0003-0000-0000-0000-000000000031"
	PermSubjectOfferingsCreateID    = "5eed0003-0000-0000-0000-000000000032"
	PermSubjectOfferingsUpdateID    = "5eed0003-0000-0000-0000-000000000033"
	PermMembershipsReadID           = "5eed0003-0000-0000-0000-000000000034"
	PermMembershipsUpdateID         = "5eed0003-0000-0000-0000-000000000035"
	PermSubjectOfferingsEnrollID    = "5eed0003-0000-0000-0000-000000000036"
	PermInvitationsCreateID         = "5eed0003-0000-0000-0000-000000000037"
	PermInvitationsReadID           = "5eed0003-0000-0000-0000-000000000038"
	PermInvitationsRevokeID         = "5eed0003-0000-0000-0000-000000000039"
	PermJoinRequestsReadID          = "5eed0003-0000-0000-0000-000000000040"
	PermJoinRequestsRejectID        = "5eed0003-0000-0000-0000-000000000041"
	PermApproveSchoolTeacherID      = "5eed0003-0000-0000-0000-000000000042"
	PermApproveSchoolStudentID      = "5eed0003-0000-0000-0000-000000000043"
	PermApproveUnitTeacherID        = "5eed0003-0000-0000-0000-000000000044"
	PermApproveUnitStudentID        = "5eed0003-0000-0000-0000-000000000045"
	PermMaterialsStudentReadID      = "5eed0003-0000-0000-0000-000000000046"
	PermMaterialsStudentDownloadID  = "5eed0003-0000-0000-0000-000000000047"
	PermMyTeachingReadOwnID         = "5eed0003-0000-0000-0000-000000000048"
	PermAssessmentsUpdateID         = "5eed0003-0000-0000-0000-000000000049"
	PermAssessmentsDeleteID         = "5eed0003-0000-0000-0000-000000000050"
	PermAssessmentsPublishID        = "5eed0003-0000-0000-0000-000000000051"
	PermAssessmentsAssignID         = "5eed0003-0000-0000-0000-000000000052"
	PermBooksReadID                 = "5eed0003-0000-0000-0000-000000000053"
	PermBooksCreateID               = "5eed0003-0000-0000-0000-000000000054"
	PermBooksUpdateID               = "5eed0003-0000-0000-0000-000000000055"
	PermBooksDeleteID               = "5eed0003-0000-0000-0000-000000000056"
	PermBooksDownloadID             = "5eed0003-0000-0000-0000-000000000057"
	PermBooksShareID                = "5eed0003-0000-0000-0000-000000000058"
	PermBookSectionsReadID          = "5eed0003-0000-0000-0000-000000000059"
	PermBookSectionsCreateID        = "5eed0003-0000-0000-0000-000000000060"
	PermBookSectionsUpdateID        = "5eed0003-0000-0000-0000-000000000061"
	PermBookSectionsDeleteID        = "5eed0003-0000-0000-0000-000000000062"
	PermMaterialsCreateID           = "5eed0003-0000-0000-0000-000000000063"
	PermMaterialsUpdateID           = "5eed0003-0000-0000-0000-000000000064"
	PermMaterialsDeleteID           = "5eed0003-0000-0000-0000-000000000065"
	PermMaterialsAssignID           = "5eed0003-0000-0000-0000-000000000066"

	TemplateListBasicID = "5eed0005-0000-0000-0000-000000000001"
	TemplateFormBasicID = "5eed0005-0000-0000-0000-000000000002"
	TemplateListReadID  = "5eed0005-0000-0000-0000-000000000003"
	TemplateDetailID    = "5eed0005-0000-0000-0000-000000000004"
	TemplateTakeID      = "5eed0005-0000-0000-0000-000000000005"
	// TemplateDetailResultID es el detalle sin acciones del resultado (HU-02.3).
	TemplateDetailResultID = "5eed0005-0000-0000-0000-000000000006"
	// TemplateReviewID es la plantilla de revisión docente de un intento (HU-02.6).
	TemplateReviewID = "5eed0005-0000-0000-0000-000000000007"
	// TemplateDetailTextID es el detalle genérico sin archivos ni acciones (HU-03.4).
	TemplateDetailTextID = "5eed0005-0000-0000-0000-000000000008"
	// TemplateDashboardID es el tablero de resumen combinado (HU-03.5).
	TemplateDashboardID = "5eed0005-0000-0000-0000-000000000009"

	ScreenAnnouncementsListID = "5eed0006-0000-0000-0000-000000000001"
	ScreenAnnouncementFormID  = "5eed0006-0000-0000-0000-000000000002"
	ScreenMyMaterialsListID   = "5eed0006-0000-0000-0000-000000000003"
	ScreenMaterialDetailID    = "5eed0006-0000-0000-0000-000000000004"

	ScreenAssignedAssessmentsListID   = "5eed0006-0000-0000-0000-000000000005"
	ScreenAssessmentTakeID            = "5eed0006-0000-0000-0000-000000000006"
	ScreenAssessmentResultID          = "5eed0006-0000-0000-0000-000000000007"
	ScreenAssessmentsManagementListID = "5eed0006-0000-0000-0000-000000000008"
	ScreenAssessmentReviewDashboardID = "5eed0006-0000-0000-0000-000000000009"
	ScreenAttemptReviewDetailID       = "5eed0006-0000-0000-0000-000000000010"
	ScreenWardGradesListID            = "5eed0006-0000-0000-0000-000000000011"
	ScreenWardAttendanceListID        = "5eed0006-0000-0000-0000-000000000012"
	ScreenWardAssessmentsListID       = "5eed0006-0000-0000-0000-000000000013"
	ScreenWardMaterialsListID         = "5eed0006-0000-0000-0000-000000000014"
	ScreenAnnouncementDetailID        = "5eed0006-0000-0000-0000-000000000015"
	ScreenGuardianDashboardID         = "5eed0006-0000-0000-0000-000000000016"
	ScreenWardMaterialDetailID        = "5eed0006-0000-0000-0000-000000000017"
	ScreenWardAssessmentResultID      = "5eed0006-0000-0000-0000-000000000018"
	ScreenSchoolAdminDashboardID      = "5eed0006-0000-0000-0000-000000000019"
	ScreenUnitsListID                 = "5eed0006-0000-0000-0000-000000000020"
	ScreenUnitsFormID                 = "5eed0006-0000-0000-0000-000000000021"
	ScreenPeriodsListID               = "5eed0006-0000-0000-0000-000000000022"
	ScreenPeriodFormID                = "5eed0006-0000-0000-0000-000000000023"
	ScreenSubjectsListID              = "5eed0006-0000-0000-0000-000000000024"
	ScreenSubjectFormID               = "5eed0006-0000-0000-0000-000000000025"
	ScreenSubjectOfferingsListID      = "5eed0006-0000-0000-0000-000000000026"
	ScreenSubjectOfferingFormID       = "5eed0006-0000-0000-0000-000000000027"
	ScreenMembershipsListID           = "5eed0006-0000-0000-0000-000000000028"
	ScreenMembershipsFormID           = "5eed0006-0000-0000-0000-000000000029"
	ScreenOfferingRosterListID        = "5eed0006-0000-0000-0000-000000000030"
	ScreenOfferingEnrollFormID        = "5eed0006-0000-0000-0000-000000000031"
	ScreenInvitationsListID           = "5eed0006-0000-0000-0000-000000000032"
	ScreenInvitationFormID            = "5eed0006-0000-0000-0000-000000000033"
	ScreenJoinRequestsListID          = "5eed0006-0000-0000-0000-000000000034"
	ScreenJoinRequestFormID           = "5eed0006-0000-0000-0000-000000000035"

	ResourceScreenAnnouncementsListID = "5eed0007-0000-0000-0000-000000000001"
	ResourceScreenAnnouncementsFormID = "5eed0007-0000-0000-0000-000000000002"
	ResourceScreenMaterialsListID     = "5eed0007-0000-0000-0000-000000000003"
	ResourceScreenMaterialsDetailID   = "5eed0007-0000-0000-0000-000000000004"

	ResourceScreenAssessmentsListID           = "5eed0007-0000-0000-0000-000000000005"
	ResourceScreenAssessmentsTakeID           = "5eed0007-0000-0000-0000-000000000006"
	ResourceScreenAssessmentsResultID         = "5eed0007-0000-0000-0000-000000000007"
	ResourceScreenAssessmentsManagementListID = "5eed0007-0000-0000-0000-000000000008"
	ResourceScreenAssessmentReviewDashboardID = "5eed0007-0000-0000-0000-000000000009"
	ResourceScreenAttemptReviewDetailID       = "5eed0007-0000-0000-0000-000000000010"
	ResourceScreenWardGradesListID            = "5eed0007-0000-0000-0000-000000000011"
	ResourceScreenWardAttendanceListID        = "5eed0007-0000-0000-0000-000000000012"
	ResourceScreenWardAssessmentsListID       = "5eed0007-0000-0000-0000-000000000013"
	ResourceScreenWardMaterialsListID         = "5eed0007-0000-0000-0000-000000000014"
	ResourceScreenAnnouncementsDetailID       = "5eed0007-0000-0000-0000-000000000015"
	ResourceScreenGuardianDashboardID         = "5eed0007-0000-0000-0000-000000000016"
	ResourceScreenWardMaterialsDetailID       = "5eed0007-0000-0000-0000-000000000017"
	ResourceScreenWardAssessmentsResultID     = "5eed0007-0000-0000-0000-000000000018"
	ResourceScreenSchoolAdminDashboardID      = "5eed0007-0000-0000-0000-000000000019"
	ResourceScreenUnitsListID                 = "5eed0007-0000-0000-0000-000000000020"
	ResourceScreenUnitsFormID                 = "5eed0007-0000-0000-0000-000000000021"
	ResourceScreenPeriodsListID               = "5eed0007-0000-0000-0000-000000000022"
	ResourceScreenPeriodsFormID               = "5eed0007-0000-0000-0000-000000000023"
	ResourceScreenSubjectsListID              = "5eed0007-0000-0000-0000-000000000024"
	ResourceScreenSubjectsFormID              = "5eed0007-0000-0000-0000-000000000025"
	ResourceScreenSubjectsOfferingsListID     = "5eed0007-0000-0000-0000-000000000026"
	ResourceScreenMembershipsListID           = "5eed0007-0000-0000-0000-000000000027"
	ResourceScreenMembershipsFormID           = "5eed0007-0000-0000-0000-000000000028"
	ResourceScreenInvitationsListID           = "5eed0007-0000-0000-0000-000000000029"
	ResourceScreenInvitationsFormID           = "5eed0007-0000-0000-0000-000000000030"
	ResourceScreenJoinRequestsListID          = "5eed0007-0000-0000-0000-000000000031"
	ResourceScreenJoinRequestsFormID          = "5eed0007-0000-0000-0000-000000000032"

	InvitationTypeTeacherID  = "5eed0008-0000-0000-0000-000000000001"
	InvitationTypeStudentID  = "5eed0008-0000-0000-0000-000000000002"
	InvitationTypeAdminID    = "5eed0008-0000-0000-0000-000000000003"
	InvitationTypeGuardianID = "5eed0008-0000-0000-0000-000000000004"
)

// Dominios de los ids derivados: los de iam.role_grants y los de
// academic.school_invitation_roles.
const (
	domRoleGrant      = 0x0004
	domInvitationRole = 0x0009
)

// Ids de las cuentas: son el `sub` de identity-core. El canje busca al
// usuario por ese id (FindByID(identity.Subject)), así que sembrar otro deja la
// cuenta sin entrar.
const (
	SuperUserID           = "00000000-0000-0000-0000-000000000001"
	SchoolAdminUserID     = "00000000-0000-0000-0000-000000000002"
	TeacherUserID         = "00000000-0000-0000-0000-000000000005"
	NonOwnerTeacherUserID = "00000000-0000-0000-0000-000000000006"
	StudentCarlosUserID   = "00000000-0000-0000-0000-000000000008"
	StudentUserID         = "00000000-0000-0000-0000-000000000009"
	StudentDiegoUserID    = "00000000-0000-0000-0000-000000000010"
	GuardianMendozaUserID = "00000000-0000-0000-0000-000000000011"
	GuardianCastroUserID  = "00000000-0000-0000-0000-000000000012"

	// Las tres cuentas sin escuela (AR-05.1): quien pide entrar con un código.
	ApplicantTeacherUserID  = "00000000-0000-0000-0000-000000000022"
	ApplicantStudentUserID  = "00000000-0000-0000-0000-000000000023"
	ApplicantGuardianUserID = "00000000-0000-0000-0000-000000000024"

	SuperEmail           = "super@edugo.test"
	SchoolAdminEmail     = "admin.sanignacio@edugo.test"
	TeacherEmail         = "prof.martinez@edugo.test"
	NonOwnerTeacherEmail = "prof.gonzalez@edugo.test"
	StudentCarlosEmail   = "est.carlos@edugo.test"
	StudentEmail         = "est.sofia@edugo.test"
	StudentDiegoEmail    = "est.diego@edugo.test"
	GuardianMendozaEmail = "tutor.mendoza@edugo.test"
	GuardianCastroEmail  = "tutor.castro@edugo.test"

	ApplicantTeacherEmail  = "prof.ibarra@edugo.test"
	ApplicantStudentEmail  = "est.lucas@edugo.test"
	ApplicantGuardianEmail = "tutor.silva@edugo.test"
)

// Ids del mundo: los de playground_v2/base, a propósito. Los fixtures del
// cliente, los textos de sus pruebas y los criterios del MVP-01 los nombran. El
// único que base no trae es AnnouncementOtherAuthorID, que nace con la línea.
const (
	SchoolSanIgnacioID = "b1000000-0000-0000-0000-000000000001"
	SchoolAcademyID    = "b3000000-0000-0000-0000-000000000003"

	UnitSanIgnacioRootID = "ac000000-0000-0000-0000-000000000001"
	UnitFifthAID         = "ac000000-0000-0000-0000-000000000003"
	UnitAcademyRootID    = "ac000000-0000-0000-0000-000000000012"
	UnitClassMondayID    = "ac000000-0000-0000-0000-000000000014"

	PeriodSanIgnacioID = "ff000000-0000-0000-0000-000000000001"
	PeriodAcademyID    = "ff000000-0000-0000-0000-000000000005"

	SubjectMathID  = "dd000000-0000-0000-0000-000000000001"
	OfferingMathID = "c5000000-0000-0000-0000-000000000001"

	MembershipStudentFifthAID      = "bb000000-0000-0000-0000-000000000003"
	MembershipTeacherFifthAID      = "bb000000-0000-0000-0000-000000000008"
	MembershipTeacherClassMondayID = "bb000000-0000-0000-0000-000000000009"

	UserRoleSuperID          = "cc000000-0000-0000-0000-000000000001"
	UserRoleTeacherIgnacioID = "cc000000-0000-0000-0000-000000000006"
	UserRoleTeacherAcademyID = "cc000000-0000-0000-0000-000000000007"
	UserRoleStudentIgnacioID = "cc000000-0000-0000-0000-000000000012"

	// AnnouncementMathTestID es el anuncio propio del docente que espera
	// `cargo xtask field-data`. AnnouncementOtherAuthorID es el de otra autora
	// (super@edugo.test), para el 403 de autoría del formulario.
	AnnouncementMathTestID    = "a3000000-0000-0000-0000-000000000002"
	AnnouncementOtherAuthorID = "a3000000-0000-0000-0000-000000000003"

	// El material de Matemáticas de 5to A con su PDF y su asignación (HU-02.1).
	// Nacen con la línea: `base` no trae material con archivo. El archivo es
	// la fila; el objeto en MinIO lo sube scripts/next-materials-upload.sh
	// del raíz (AR-02.6, propuesta 6).
	MaterialFractionsID      = "e1000000-0000-0000-0000-000000000001"
	MaterialFractionsFileID  = "e2000000-0000-0000-0000-000000000001"
	MaterialAssignmentMathID = "e3000000-0000-0000-0000-000000000001"

	// El libro de prof.martinez en San Ignacio (AR-06.11b). Su PDF lo suben los mismos guiones.
	BookFractionsID = "b0000000-0000-0000-0000-000000000001"

	// Sus dos secciones, una de cada docente (AR-06.12).
	BookSectionFractionsID = "b2000000-0000-0000-0000-000000000001"
	BookSectionExercisesID = "b2000000-0000-0000-0000-000000000002"

	// Las cinco evaluaciones de Matemáticas de 5to A (HU-02.2, decisión 6), su
	// asignación a la oferta y los dos intentos ya entregados de sofia. Nacen
	// con la línea. Las preguntas, las opciones y las respuestas llevan ids
	// derivados de su rango (studentAssessmentID).
	AssessmentFractionsID = "e4000000-0000-0000-0000-000000000001" // E-1
	AssessmentTimedID     = "e4000000-0000-0000-0000-000000000002" // E-2
	AssessmentClosedID    = "e4000000-0000-0000-0000-000000000003" // E-3
	AssessmentReadingID   = "e4000000-0000-0000-0000-000000000004" // E-4
	AssessmentIntegersID  = "e4000000-0000-0000-0000-000000000005" // E-5

	AssessmentAssignmentFractionsID = "e7000000-0000-0000-0000-000000000001"
	AssessmentAssignmentTimedID     = "e7000000-0000-0000-0000-000000000002"
	AssessmentAssignmentClosedID    = "e7000000-0000-0000-0000-000000000003"
	AssessmentAssignmentReadingID   = "e7000000-0000-0000-0000-000000000004"
	AssessmentAssignmentIntegersID  = "e7000000-0000-0000-0000-000000000005"

	AttemptReadingPassedID  = "e8000000-0000-0000-0000-000000000001" // E-4, aprobado
	AttemptIntegersFailedID = "e8000000-0000-0000-0000-000000000002" // E-5, reprobado

	AttemptReviewReadingOpenID = "ea000000-0000-0000-0000-000000000001"

	// Datos de revisión docente (HU-02.5, propuesta 8): dos alumnos de relleno
	// de 5.º A sin login en identity-core, una evaluación propia de
	// prof.martinez (distinta de las de est.sofia) y dos intentos pending_review.
	FillerStudentMateoUserID     = "eb000000-0000-0000-0000-000000000001"
	FillerStudentValentinaUserID = "eb000000-0000-0000-0000-000000000002"

	FillerStudentMateoEmail     = "mateo.silva.relleno@edugo.test"
	FillerStudentValentinaEmail = "valentina.perez.relleno@edugo.test"

	MembershipFillerMateoID     = "ec000000-0000-0000-0000-000000000001"
	MembershipFillerValentinaID = "ec000000-0000-0000-0000-000000000002"

	UserRoleFillerMateoID     = "ed000000-0000-0000-0000-000000000001"
	UserRoleFillerValentinaID = "ed000000-0000-0000-0000-000000000002"

	AssessmentReviewID           = "e4000000-0000-0000-0000-000000000006"
	AssessmentAssignmentReviewID = "e7000000-0000-0000-0000-000000000006"

	AttemptReviewMateoID     = "e8000000-0000-0000-0000-000000000003"
	AttemptReviewValentinaID = "e8000000-0000-0000-0000-000000000004"

	// Calificación y cierre de revisión (HU-02.6): docente no titular en 5.º A
	// (propuesta 13, ADR 0034) y 5.ª pregunta abierta con respuesta `cancelled`
	// en el intento pending_review de Mateo (propuesta E4, R-149).
	MembershipNonOwnerTeacherFifthAID = "bb000000-0000-0000-0000-000000000010"
	UserRoleNonOwnerTeacherIgnacioID  = "cc000000-0000-0000-0000-000000000008"

	QuestionReviewCancelledID         = "e5000000-0000-0000-0000-000000000105"
	AttemptAnswerMateoCancelledID     = "e9000000-0000-0000-0000-000000000109"
	AttemptAnswerValentinaExtraOpenID = "e9000000-0000-0000-0000-000000000110"

	// Representante y acudidos en la línea nueva (AR-03.1): mismos UUID de `base`
	// salvo Diego, cuya membresía bb…04 entra en 5to A (propuesta 2, R-169).
	MembershipCarlosFifthAID      = "bb000000-0000-0000-0000-000000000001"
	MembershipCarlosClassMondayID = "bb000000-0000-0000-0000-000000000002"
	MembershipDiegoFifthAID       = "bb000000-0000-0000-0000-000000000004"

	UserRoleStudentCarlosIgnacioID   = "cc000000-0000-0000-0000-000000000010"
	UserRoleStudentCarlosAcademyID   = "cc000000-0000-0000-0000-000000000011"
	UserRoleStudentDiegoIgnacioID    = "cc000000-0000-0000-0000-000000000013"
	UserRoleGuardianMendozaIgnacioID = "cc000000-0000-0000-0000-000000000017"
	UserRoleGuardianCastroIgnacioID  = "cc000000-0000-0000-0000-000000000018"
	UserRoleGuardianCastroAcademyID  = "cc000000-0000-0000-0000-000000000019"

	GuardianRelationMendozaSofiaID        = "9a000000-0000-0000-0000-000000000001"
	GuardianRelationCastroCarlosIgnacioID = "9a000000-0000-0000-0000-000000000002"
	GuardianRelationCastroCarlosAcademyID = "9a000000-0000-0000-0000-000000000003"
	GuardianRelationCastroDiegoIgnacioID  = "9a000000-0000-0000-0000-000000000004"

	// Notas y asistencia del representante (HU-03.3): ids de `base` donde la
	// fila existe, y rango propio `ee…` / `ef…` para la de Carlos en la Academia.
	SubjectEnglishA2ID  = "dd000000-0000-0000-0000-000000000007"
	OfferingEnglishA2ID = "c5000000-0000-0000-0000-000000000002"

	GradeCarlosIgnacioID = "a0000000-0000-0000-0000-000000000001"
	GradeSofiaIgnacioID  = "a0000000-0000-0000-0000-000000000003"
	GradeDiegoIgnacioID  = "a0000000-0000-0000-0000-000000000004"
	GradeCarlosAcademyID = "ee000000-0000-0000-0000-000000000001"

	AttendanceCarlosIgnacioDay1ID = "a1000000-0000-0000-0000-000000000001"
	AttendanceCarlosIgnacioDay2ID = "a1000000-0000-0000-0000-000000000003"
	AttendanceCarlosIgnacioDay3ID = "a1000000-0000-0000-0000-000000000005"
	AttendanceSofiaIgnacioDay1ID  = "a1000000-0000-0000-0000-000000000002"
	AttendanceSofiaIgnacioDay2ID  = "a1000000-0000-0000-0000-000000000004"
	AttendanceSofiaIgnacioDay3ID  = "a1000000-0000-0000-0000-000000000006"
	AttendanceDiegoIgnacioDay1ID  = "a1000000-0000-0000-0000-000000000007"
	AttendanceDiegoIgnacioDay2ID  = "a1000000-0000-0000-0000-000000000008"
	AttendanceCarlosAcademyDay1ID = "ef000000-0000-0000-0000-000000000001"
	AttendanceCarlosAcademyDay2ID = "ef000000-0000-0000-0000-000000000002"

	// Datos añadidos en HU-03.4 (propuesta 4, R-169): material sin asignar en
	// San Ignacio para medir la deuda 105 y anuncio de Academia para distinguir
	// escuelas al representante.
	MaterialUnassignedFractionsID = "e1000000-0000-0000-0000-000000000002"
	AnnouncementAcademyParentsID  = "a3000000-0000-0000-0000-000000000004"

	// Directivo en la línea nueva (AR-04.1): mismos UUID de `base`,
	// membresía sin unidad y tipo `admin`.
	MembershipSchoolAdminSanIgnacioID = "bb000000-0000-0000-0000-000000000014"
	UserRoleSchoolAdminIgnacioID      = "cc000000-0000-0000-0000-000000000002"

	// Directivo de dos escuelas (HU-04.1b): Elena Rojas, con membresía sin
	// unidad en San Ignacio y en la Academia. El canje no le resuelve contexto.
	TwoSchoolsAdminUserID              = "00000000-0000-0000-0000-000000000003"
	TwoSchoolsAdminEmail               = "directora.rojas@edugo.test"
	MembershipTwoSchoolsAdminIgnacioID = "bb000000-0000-0000-0000-000000000015"
	MembershipTwoSchoolsAdminAcademyID = "bb000000-0000-0000-0000-000000000016"
	UserRoleTwoSchoolsAdminIgnacioID   = "cc000000-0000-0000-0000-000000000003"
	UserRoleTwoSchoolsAdminAcademyID   = "cc000000-0000-0000-0000-000000000004"

	// Para asignar a varias clases (AR-06.8): 5to B con Matemáticas y su alumna, y Lenguaje
	// en 5to A. Son ids libres también en playground_v2.
	UnitFifthBID                   = "ac000000-0000-0000-0000-000000000015"
	SubjectLanguageID              = "dd000000-0000-0000-0000-000000000008"
	OfferingMathFifthBID           = "c5000000-0000-0000-0000-000000000005"
	OfferingLanguageID             = "c5000000-0000-0000-0000-000000000006"
	StudentEmiliaUserID            = "00000000-0000-0000-0000-000000000025"
	StudentEmiliaEmail             = "est.emilia@edugo.test"
	MembershipEmiliaFifthBID       = "bb000000-0000-0000-0000-000000000029"
	UserRoleStudentEmiliaIgnacioID = "cc000000-0000-0000-0000-000000000028"
)

// id convierte un literal de este fichero a uuid.UUID. Un literal malformado
// queda como uuid.Nil, y Validate lo rechaza con el nombre de la fila antes de
// escribir nada: el seed no entra en pánico.
func id(s string) uuid.UUID {
	parsed, err := uuid.Parse(s)
	if err != nil {
		return uuid.Nil
	}
	return parsed
}

// derivedID arma un id del rango del paquete para el dominio y el ordinal dados.
func derivedID(domain, n int) uuid.UUID {
	return id(fmt.Sprintf("5eed%04x-0000-0000-0000-%012d", domain, n))
}
