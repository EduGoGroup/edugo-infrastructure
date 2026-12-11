package next

import (
	"encoding/json"
	"time"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
)

// ReviewAssessmentTitle es el título de la evaluación propia de prof.martinez
// con dos intentos `pending_review` de alumnos de relleno (HU-02.5, propuesta 8).
const ReviewAssessmentTitle = "Evaluación de geometría"

// buildReviewAssessment suma al mundo los dos alumnos de relleno de 5.º A
// (sin login en identity-core), una evaluación propia de prof.martinez con
// 2 preguntas de opción múltiple, 1 abierta y 1 corta, su asignación a
// OfferingMathID y dos intentos `pending_review`.
func buildReviewAssessment(w *World) {
	sanIgnacio := id(SchoolSanIgnacioID)
	fifthA := id(UnitFifthAID)
	studentType := id(InvitationTypeStudentID)
	studentRole := id(RoleStudentID)
	author := id(MembershipTeacherFifthAID)
	super := id(SuperUserID)
	subject := id(SubjectMathID)
	offering := id(OfferingMathID)
	period := id(PeriodSanIgnacioID)
	emptyJSON := json.RawMessage(`{}`)
	enrolledAt := utc(2026, time.March, 1, 9)

	type fillerStudent struct {
		userID       string
		email        string
		firstName    string
		lastName     string
		membershipID string
		userRoleID   string
	}
	fillers := []fillerStudent{
		{
			userID: FillerStudentMateoUserID, email: FillerStudentMateoEmail,
			firstName: "Mateo", lastName: "Silva",
			membershipID: MembershipFillerMateoID, userRoleID: UserRoleFillerMateoID,
		},
		{
			userID: FillerStudentValentinaUserID, email: FillerStudentValentinaEmail,
			firstName: "Valentina", lastName: "Pérez",
			membershipID: MembershipFillerValentinaID, userRoleID: UserRoleFillerValentinaID,
		},
	}

	for _, f := range fillers {
		uid := id(f.userID)
		mid := id(f.membershipID)
		w.Users = append(w.Users, entities.User{
			ID: uid, Email: f.email, FirstName: f.firstName, LastName: f.lastName, IsActive: true,
		})
		w.Memberships = append(w.Memberships, entities.Membership{
			ID: mid, UserID: uid, SchoolID: sanIgnacio, AcademicUnitID: &fifthA,
			InvitationTypeID: studentType, Status: "active", Metadata: emptyJSON, EnrolledAt: enrolledAt,
		})
		w.UserRoles = append(w.UserRoles, entities.UserRole{
			ID: id(f.userRoleID), UserID: uid, RoleID: studentRole, SchoolID: &sanIgnacio,
			IsActive: true, GrantedBy: &super, GrantedAt: enrolledAt,
		})
		w.Enrollments = append(w.Enrollments, entities.SubjectOfferingEnrollment{
			OfferingID: offering, StudentMembershipID: mid, SubjectID: subject, PeriodID: period,
			EnrolledAt: enrolledAt,
		})
	}

	created := utc(2026, time.March, 15, 9)
	assessmentID := id(AssessmentReviewID)
	w.Assessments = append(w.Assessments, entities.Assessment{
		ID: assessmentID, SchoolID: sanIgnacio, CreatedByMembershipID: author, SubjectID: subject,
		Title: ReviewAssessmentTitle, Description: ptr("Figuras planas, perímetro y área en 5.º A."),
		SourceType: "manual", Status: "published", Purpose: "exam",
		QuestionsCount: 4, PassingScore: 60, PassThreshold: 60,
		ShowCorrectAnswers: true, CreatedAt: created, UpdatedAt: created,
	})
	w.AssessmentAssignments = append(w.AssessmentAssignments, entities.AssessmentAssignment{
		ID: id(AssessmentAssignmentReviewID), AssessmentID: assessmentID,
		SubjectOfferingID: offering, AssignedByMembershipID: author,
		DueDate: ptr(utc(2026, time.December, 20, 23)), AssignedAt: created,
		CreatedAt: created, UpdatedAt: created,
	})

	type qSpec struct {
		qType   string
		text    string
		points  int
		correct *string
		options []string
	}
	specs := []qSpec{
		{
			qType: qMultipleChoice, text: "¿Cuántos lados tiene un hexágono?", points: 2,
			correct: ptr("6"), options: []string{"5", "6", "8"},
		},
		{
			qType: qMultipleChoice, text: "¿Cuál es el perímetro de un cuadrado de lado 4 cm?", points: 2,
			correct: ptr("16 cm"), options: []string{"8 cm", "12 cm", "16 cm"},
		},
		{
			qType: qOpenEnded, text: "Explica con tus palabras la diferencia entre perímetro y área.", points: 3,
		},
		{
			qType: qShortAnswer, text: "¿Cómo se llama un triángulo con sus tres lados iguales?", points: 3,
			correct: ptr("equilátero"),
		},
	}

	qn, on := 100, 100
	questions := make([]entities.Question, 0, len(specs))
	for i, s := range specs {
		qn++
		q := entities.Question{
			ID: rangedID(rangeQuestion, qn), AssessmentID: assessmentID,
			SortOrder: i + 1, QuestionText: s.text, QuestionType: s.qType,
			CorrectAnswer: s.correct, Points: s.points, LLMPrepStatus: "none",
			CreatedAt: created, UpdatedAt: created,
		}
		w.Questions = append(w.Questions, q)
		questions = append(questions, q)
		for j, opt := range s.options {
			on++
			w.QuestionOptions = append(w.QuestionOptions, entities.QuestionOption{
				ID: rangedID(rangeOption, on), QuestionID: q.ID,
				OptionText: opt, SortOrder: j + 1, CreatedAt: created, UpdatedAt: created,
			})
		}
	}

	type givenAnswer struct {
		text         string
		reviewStatus string
		isCorrect    *bool
		points       float64
	}
	type pendingSpec struct {
		attemptID    string
		membershipID string
		started      time.Time
		spentSeconds int
		answers      []givenAnswer
	}
	attempts := []pendingSpec{
		{
			attemptID: AttemptReviewMateoID, membershipID: MembershipFillerMateoID,
			started: utc(2026, time.March, 18, 10), spentSeconds: 540,
			answers: []givenAnswer{
				{text: "6", reviewStatus: "auto_graded", isCorrect: ptr(true), points: 2},
				{text: "16 cm", reviewStatus: "auto_graded", isCorrect: ptr(true), points: 2},
				{text: "El perímetro es el borde y el área es lo de adentro.", reviewStatus: "pending", isCorrect: nil, points: 0},
				{text: "isósceles", reviewStatus: "pending", isCorrect: ptr(false), points: 0},
			},
		},
		{
			attemptID: AttemptReviewValentinaID, membershipID: MembershipFillerValentinaID,
			started: utc(2026, time.March, 18, 11), spentSeconds: 610,
			answers: []givenAnswer{
				{text: "6", reviewStatus: "auto_graded", isCorrect: ptr(true), points: 2},
				{text: "12 cm", reviewStatus: "auto_graded", isCorrect: ptr(false), points: 0},
				{text: "El perímetro suma los lados y el área mide la superficie.", reviewStatus: "pending", isCorrect: nil, points: 0},
				{text: "equilátero", reviewStatus: "auto_graded", isCorrect: ptr(true), points: 3},
			},
		},
	}

	an := 100
	for _, a := range attempts {
		completed := a.started.Add(time.Duration(a.spentSeconds) * time.Second)
		answers := make([]entities.AssessmentAttemptAnswer, 0, len(a.answers))
		for idx, g := range a.answers {
			an++
			q := questions[idx]
			answers = append(answers, entities.AssessmentAttemptAnswer{
				ID: rangedID(rangeAnswer, an), AttemptID: id(a.attemptID), QuestionIndex: idx,
				QuestionID: ptr(q.ID), StudentAnswer: ptr(g.text),
				ReviewStatus: g.reviewStatus, IsCorrect: g.isCorrect,
				PointsEarned: ptr(g.points), MaxPoints: ptr(float64(q.Points)),
				CreatedAt: completed, UpdatedAt: completed,
			})
		}
		score, maxScore, pct := attemptScore(answers)
		w.AttemptAnswers = append(w.AttemptAnswers, answers...)
		w.Attempts = append(w.Attempts, entities.AssessmentAttempt{
			ID: id(a.attemptID), AssessmentID: assessmentID,
			StudentMembershipID: id(a.membershipID),
			StartedAt:           a.started, CompletedAt: ptr(completed),
			Score: ptr(score), MaxScore: ptr(maxScore), Percentage: ptr(pct),
			TimeSpentSeconds: ptr(a.spentSeconds), Status: "pending_review",
			CreatedAt: a.started, UpdatedAt: completed,
		})
	}
}
