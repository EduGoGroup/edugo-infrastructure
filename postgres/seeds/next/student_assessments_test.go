package next

import (
	"strings"
	"testing"
	"time"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
)

// seededAt es el día de la siembra de la HU-02.2: la ventana de E-3 tiene que
// haber cerrado antes.
var seededAt = utc(2026, time.December, 5, 0)

// TestTheSixAssessmentsAreSeeded fija las seis evaluaciones de 5to A (las cinco
// de la HU-02.2 más la de revisión de la HU-02.5, R-146): de la docente, de
// Matemáticas, publicadas y de examen, con el umbral en 60 en las dos columnas,
// sus preguntas y una asignación cada una a la oferta de sofia.
func TestTheSixAssessmentsAreSeeded(t *testing.T) {
	w := BuildWorld()
	if len(w.Assessments) != 6 || len(w.AssessmentAssignments) != 6 {
		t.Fatalf("assessments/assignments = %d/%d, want 6/6", len(w.Assessments), len(w.AssessmentAssignments))
	}

	byID := map[string]entities.Assessment{}
	for _, a := range w.Assessments {
		byID[a.ID.String()] = a
		if a.Status != "published" || a.Purpose != "exam" || !a.ShowCorrectAnswers {
			t.Errorf("%q: status/purpose/show_correct_answers = %s/%s/%v", a.Title, a.Status, a.Purpose, a.ShowCorrectAnswers)
		}
		if a.PassingScore != 60 || a.PassThreshold != 60 {
			t.Errorf("%q: passing_score/pass_threshold = %d/%d, want 60/60", a.Title, a.PassingScore, a.PassThreshold)
		}
		if a.CreatedByMembershipID.String() != MembershipTeacherFifthAID || a.SubjectID.String() != SubjectMathID ||
			a.SchoolID.String() != SchoolSanIgnacioID {
			t.Errorf("%q: author/subject/school = %s/%s/%s", a.Title, a.CreatedByMembershipID, a.SubjectID, a.SchoolID)
		}
	}
	for _, as := range w.AssessmentAssignments {
		if as.SubjectOfferingID.String() != OfferingMathID || as.AssignedByMembershipID.String() != MembershipTeacherFifthAID {
			t.Errorf("assignment %s = %+v", as.ID, as)
		}
		if _, ok := byID[as.AssessmentID.String()]; !ok {
			t.Errorf("assignment %s points at %s", as.ID, as.AssessmentID)
		}
	}

	types := questionTypesOf(w)
	want := map[string]string{
		AssessmentFractionsID: "multiple_choice,true_false,multiple_select,short_answer,open_ended",
		AssessmentTimedID:     "multiple_choice,multiple_choice,multiple_choice,open_ended",
		AssessmentClosedID:    "multiple_choice",
		AssessmentReadingID:   "multiple_choice,true_false,open_ended,short_answer",
		AssessmentIntegersID:  "multiple_choice,multiple_choice,multiple_choice",
	}
	titles := map[string]string{
		AssessmentFractionsID: "Prueba de fracciones", AssessmentTimedID: "Control cronometrado",
		AssessmentClosedID: "Evaluación cerrada", AssessmentReadingID: "Comprensión lectora",
		AssessmentIntegersID: "Repaso de enteros",
	}
	for assessmentID, wantTypes := range want {
		if got := strings.Join(types[assessmentID], ","); got != wantTypes {
			t.Errorf("%s question types = %s, want %s", titles[assessmentID], got, wantTypes)
		}
		if byID[assessmentID].Title != titles[assessmentID] {
			t.Errorf("%s title = %q", assessmentID, byID[assessmentID].Title)
		}
	}

	// E-1 y E-2 sin máximo; E-2 cronometrada a 2 minutos; E-3 con la ventana
	// cerrada antes de la siembra; E-4 y E-5 con un solo intento.
	e1, e2, e3 := byID[AssessmentFractionsID], byID[AssessmentTimedID], byID[AssessmentClosedID]
	if e1.MaxAttempts != nil || e1.IsTimed || e1.AvailableUntil != nil {
		t.Errorf("E-1 = max %v, timed %v, until %v", e1.MaxAttempts, e1.IsTimed, e1.AvailableUntil)
	}
	if e2.MaxAttempts != nil || !e2.IsTimed || e2.TimeLimitMinutes == nil || *e2.TimeLimitMinutes != 2 {
		t.Errorf("E-2 = max %v, timed %v, limit %v", e2.MaxAttempts, e2.IsTimed, e2.TimeLimitMinutes)
	}
	if e3.AvailableUntil == nil || !e3.AvailableUntil.Before(seededAt) || e3.AvailableUntil.Location() != time.UTC {
		t.Errorf("E-3 available_until = %v, want a UTC past before %s", e3.AvailableUntil, seededAt)
	}
	for _, key := range []string{AssessmentReadingID, AssessmentIntegersID} {
		if m := byID[key].MaxAttempts; m == nil || *m != 1 {
			t.Errorf("%s max_attempts = %v, want 1", titles[key], m)
		}
	}
}

// TestDueDatesDoNotExpire (AR-06.3): lo que hay que poder empezar vence en 2030,
// en una fecha fija; lo que se sembró vencido sigue vencido, que es lo que prueba.
func TestDueDatesDoNotExpire(t *testing.T) {
	open := map[string]bool{AssessmentFractionsID: true, AssessmentTimedID: true, AssessmentReviewID: true}
	for _, a := range BuildWorld().AssessmentAssignments {
		id := a.AssessmentID.String()
		if a.DueDate == nil {
			t.Fatalf("%s: no due date", id)
		}
		if open[id] && !a.DueDate.Equal(time.Date(2030, time.December, 18, 23, 0, 0, 0, time.UTC)) {
			t.Errorf("%s: due %s, want 2030-12-18 23:00 UTC", id, a.DueDate)
		}
		if !open[id] && !a.DueDate.Before(seededAt) {
			t.Errorf("%s: due %s, want it already past on %s", id, a.DueDate, seededAt)
		}
	}
}

// TestTheSubmittedAttemptsLeaveTheirLimit fija los dos intentos de sofia: E-4
// queda aprobada (71,43 %) con una correcta, una incorrecta, la abierta revisada
// con 1 de 2 y la corta cancelada; E-5 queda reprobada y sin cupo.
func TestTheSubmittedAttemptsLeaveTheirLimit(t *testing.T) {
	w := BuildWorld()
	if len(w.Attempts) != 4 || len(w.AttemptReviews) != 1 {
		t.Fatalf("attempts/reviews = %d/%d, want 4/1", len(w.Attempts), len(w.AttemptReviews))
	}
	attempts := map[string]entities.AssessmentAttempt{}
	for _, a := range w.Attempts {
		if a.AssessmentID.String() == AssessmentReviewID {
			continue
		}
		attempts[a.ID.String()] = a
		if a.Status != "completed" || a.StudentMembershipID.String() != MembershipStudentFifthAID ||
			a.CompletedAt == nil || !a.CompletedAt.After(a.StartedAt) {
			t.Errorf("attempt %s = %+v", a.ID, a)
		}
	}

	passed := attempts[AttemptReadingPassedID]
	if passed.AssessmentID.String() != AssessmentReadingID || *passed.Score != 5 || *passed.MaxScore != 7 ||
		*passed.Percentage != 71.43 || *passed.Percentage < StudentAssessmentsPassingScore {
		t.Errorf("E-4 attempt = %v of %v, %v %%", *passed.Score, *passed.MaxScore, *passed.Percentage)
	}
	if passed.TeacherFeedback == nil || *passed.TeacherFeedback != ReadingAttemptFeedback {
		t.Errorf("E-4 teacher_feedback = %v", passed.TeacherFeedback)
	}
	failed := attempts[AttemptIntegersFailedID]
	if failed.AssessmentID.String() != AssessmentIntegersID || *failed.Percentage >= StudentAssessmentsPassingScore {
		t.Errorf("E-5 attempt = %v %%, want below 60", *failed.Percentage)
	}

	var statuses []string
	for _, a := range w.AttemptAnswers {
		if a.AttemptID.String() == AttemptReadingPassedID {
			statuses = append(statuses, a.ReviewStatus)
		}
	}
	if strings.Join(statuses, ",") != "auto_graded,auto_graded,reviewed,cancelled" {
		t.Errorf("E-4 answer statuses = %v", statuses)
	}

	review := w.AttemptReviews[0]
	var open entities.AssessmentAttemptAnswer
	for _, a := range w.AttemptAnswers {
		if a.ID == review.AttemptAnswerID {
			open = a
		}
	}
	if open.ReviewStatus != "reviewed" || *open.PointsEarned != 1 || *open.MaxPoints != 2 {
		t.Errorf("reviewed answer = %+v", open)
	}
	if review.PointsAwarded != 1 || review.ReviewSource != "teacher" ||
		review.ReviewerMembershipID.String() != MembershipTeacherFifthAID ||
		review.Feedback == nil || *review.Feedback != ReadingOpenReviewFeedback {
		t.Errorf("review = %+v", review)
	}
}

// TestValidateNamesTheBrokenAssessmentRow son los casos rojos de esta parte
// del mundo: cada mutación rompe una regla y el error nombra la fila.
func TestValidateNamesTheBrokenAssessmentRow(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*World)
		want   string
	}{
		{
			name:   "multiple choice whose answer is not an option",
			mutate: func(w *World) { w.Questions[0].CorrectAnswer = ptr("5/10") },
			want:   `pregunta "¿Qué fracción es equivalente a 1/2?": su respuesta correcta no es una de sus opciones`,
		},
		{
			name:   "multiple select that is not a JSON array",
			mutate: func(w *World) { w.Questions[2].CorrectAnswer = ptr("4/6") },
			want:   "no es un array JSON de textos",
		},
		{
			name:   "true/false that is not true or false",
			mutate: func(w *World) { w.Questions[1].CorrectAnswer = ptr("Verdadero") },
			want:   `no es "true" ni "false"`,
		},
		{
			name:   "attempt whose score is not the one of its answers",
			mutate: func(w *World) { w.Attempts[0].Percentage = ptr(80.0) },
			want:   "intento " + AttemptReadingPassedID + ": su puntaje",
		},
		{
			name:   "answer to a question of another assessment",
			mutate: func(w *World) { w.AttemptAnswers[0].QuestionID = ptr(w.Questions[0].ID) },
			want:   "su pregunta no es la 0 de la evaluación de su intento",
		},
		{
			name:   "questions_count that does not match",
			mutate: func(w *World) { w.Assessments[0].QuestionsCount = 4 },
			want:   `evaluación "Prueba de fracciones": questions_count 4`,
		},
		{
			name:   "assignment of an assessment that is not in the world",
			mutate: func(w *World) { w.AssessmentAssignments[0].AssessmentID = w.Attempts[0].ID },
			want:   "asignación de evaluación " + AssessmentAssignmentFractionsID,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, w := BuildContract(), BuildWorld()
			tc.mutate(&w)
			err := Validate(c, w)
			if err == nil {
				t.Fatalf("Validate passed, want an error containing %q", tc.want)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("Validate error = %q, want it to contain %q", err, tc.want)
			}
			t.Logf("rojo, como debe: %v", err)
		})
	}
}

// questionTypesOf devuelve los tipos de las preguntas de cada evaluación, en su
// orden.
func questionTypesOf(w World) map[string][]string {
	out := map[string][]string{}
	for _, q := range w.Questions {
		out[q.AssessmentID.String()] = append(out[q.AssessmentID.String()], q.QuestionType)
	}
	return out
}
