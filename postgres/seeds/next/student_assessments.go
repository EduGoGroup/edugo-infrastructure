package next

import (
	"encoding/json"
	"fmt"
	"math"
	"time"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Las evaluaciones del estudiante (HU-02.2, decisión 6): cinco evaluaciones de
// Matemáticas de 5to A, publicadas y de examen, asignadas a la oferta que
// sembró la HU-02.1 (sofia ya está inscrita). Cada una deja recorrer un camino
// de la toma sin recrear la base:
//   - E-1, sin tiempo ni máximo, con una pregunta de cada tipo: el recorrido
//     principal y el corte. Su abierta queda en revisión, así que nunca queda
//     aprobada y cada front empieza un intento nuevo.
//   - E-2, cronometrada a 2 minutos: el tiempo.
//   - E-3, con la ventana cerrada: ATTEMPT_WINDOW_CLOSED.
//   - E-4, máximo 1 y un intento aprobado (71 %): ASSESSMENT_ALREADY_PASSED.
//   - E-5, máximo 1 y un intento reprobado: ATTEMPT_MAX_REACHED.

// Los tipos de pregunta, los mismos del CHECK de assessment.question.
const (
	qMultipleChoice = "multiple_choice"
	qMultipleSelect = "multiple_select"
	qTrueFalse      = "true_false"
	qShortAnswer    = "short_answer"
	qOpenEnded      = "open_ended"
)

// Títulos de las cinco evaluaciones, como los nombran la ficha y las recetas.
const (
	AssessmentFractionsTitle = "Prueba de fracciones"
	AssessmentTimedTitle     = "Control cronometrado"
	AssessmentClosedTitle    = "Evaluación cerrada"
	AssessmentReadingTitle   = "Comprensión lectora"
	AssessmentIntegersTitle  = "Repaso de enteros"
)

// StudentAssessmentsPassingScore es el umbral de las cinco, en %. Va en las dos
// columnas: passing_score (el «ya aprobada» de start) y pass_threshold (el
// veredicto del resultado), que por defecto valen 60 y 70.
const StudentAssessmentsPassingScore = 60

// TimedAssessmentMinutes es el límite de E-2.
const TimedAssessmentMinutes = 2

// OpenAssessmentsDue es el vencimiento de las evaluaciones que tienen que poder
// empezarse (AR-06.3). Es una fecha fija y lejana, no relativa a hoy: la versión
// de la línea lleva la huella de sus filas, y una fecha que se mueve dejaría la
// base «desactualizada» cada día.
var OpenAssessmentsDue = utc(2030, time.December, 18, 23)

// ClosedAssessmentUntil es el cierre de la ventana de E-3: un pasado fijo
// (anterior a la siembra del 2026-12-05) para que la línea sea determinista.
var ClosedAssessmentUntil = utc(2026, time.December, 1, 0)

// Rangos de los ids derivados de esta parte del mundo.
const (
	rangeQuestion = "e5000000"
	rangeOption   = "e6000000"
	rangeAnswer   = "e9000000"
)

// rangedID arma el id n-ésimo de un rango del mundo («e5000000-…-000000000001»).
func rangedID(prefix string, n int) uuid.UUID {
	return id(fmt.Sprintf("%s-0000-0000-0000-%012d", prefix, n))
}

type questionDef struct {
	Type    string
	Text    string
	Correct *string
	Options []string
	Points  int
}

type assessmentDef struct {
	ID, AssignmentID   string
	Title, Description string
	MaxAttempts        *int
	IsTimed            bool
	TimeLimit          *int
	AvailableUntil     *time.Time
	DueDate            time.Time
	Questions          []questionDef
}

// selectAnswer es el correct_answer de una multiple_select: un array JSON de
// textos de opción.
func selectAnswer(texts ...string) *string {
	raw, err := json.Marshal(texts)
	if err != nil {
		return nil
	}
	return ptr(string(raw))
}

var trueFalseOptions = []string{"Verdadero", "Falso"}

func studentAssessmentDefs() []assessmentDef {
	return []assessmentDef{
		{
			ID: AssessmentFractionsID, AssignmentID: AssessmentAssignmentFractionsID,
			Title: AssessmentFractionsTitle, Description: "Fracciones equivalentes: reconocerlas y simplificarlas.",
			DueDate: OpenAssessmentsDue,
			Questions: []questionDef{
				{Type: qMultipleChoice, Text: "¿Qué fracción es equivalente a 1/2?", Correct: ptr("2/4"), Options: []string{"2/4", "1/3", "3/5"}, Points: 1},
				{Type: qTrueFalse, Text: "3/6 y 1/2 son fracciones equivalentes.", Correct: ptr("true"), Options: trueFalseOptions, Points: 1},
				{Type: qMultipleSelect, Text: "¿Cuáles de estas fracciones son equivalentes a 2/3?", Correct: selectAnswer("4/6", "6/9"), Options: []string{"4/6", "3/4", "6/9", "2/5"}, Points: 2},
				{Type: qShortAnswer, Text: "Simplifica 4/8 a su mínima expresión.", Correct: ptr("1/2"), Points: 1},
				{Type: qOpenEnded, Text: "Explica con tus palabras cómo sabes si dos fracciones son equivalentes.", Points: 2},
			},
		},
		{
			ID: AssessmentTimedID, AssignmentID: AssessmentAssignmentTimedID,
			Title: AssessmentTimedTitle, Description: "Cuatro preguntas en dos minutos.",
			IsTimed: true, TimeLimit: ptr(TimedAssessmentMinutes),
			DueDate: OpenAssessmentsDue,
			Questions: []questionDef{
				{Type: qMultipleChoice, Text: "¿Cuánto es 3/4 + 1/4?", Correct: ptr("1"), Options: []string{"1", "4/8", "2/4"}, Points: 1},
				{Type: qMultipleChoice, Text: "¿Cuál de estas fracciones es mayor?", Correct: ptr("2/3"), Options: []string{"2/3", "3/5", "1/2"}, Points: 1},
				{Type: qMultipleChoice, Text: "¿Cuánto es la mitad de 3/5?", Correct: ptr("3/10"), Options: []string{"3/10", "6/10", "3/5"}, Points: 1},
				{Type: qOpenEnded, Text: "Describe un ejemplo de fracción en tu vida diaria.", Points: 2},
			},
		},
		{
			ID: AssessmentClosedID, AssignmentID: AssessmentAssignmentClosedID,
			Title: AssessmentClosedTitle, Description: "Su ventana ya cerró.",
			AvailableUntil: ptr(ClosedAssessmentUntil),
			DueDate:        ClosedAssessmentUntil,
			Questions: []questionDef{
				{Type: qMultipleChoice, Text: "Una pizza se parte en 8 y comes 3 trozos. ¿Qué fracción comiste?", Correct: ptr("3/8"), Options: []string{"3/8", "5/8", "8/3"}, Points: 1},
			},
		},
		{
			ID: AssessmentReadingID, AssignmentID: AssessmentAssignmentReadingID,
			Title: AssessmentReadingTitle, Description: "Leer un problema antes de resolverlo.",
			MaxAttempts: ptr(1), DueDate: utc(2026, time.November, 25, 23),
			Questions: []questionDef{
				{Type: qMultipleChoice, Text: "En «Ana reparte 12 manzanas entre 3 amigos», ¿qué operación se pide?", Correct: ptr("División"), Options: []string{"División", "Suma", "Resta"}, Points: 4},
				{Type: qTrueFalse, Text: "«El doble de 5» significa 5 + 2.", Correct: ptr("false"), Options: trueFalseOptions, Points: 1},
				{Type: qOpenEnded, Text: "Explica con tus palabras qué pregunta el problema de Ana.", Points: 2},
				{Type: qShortAnswer, Text: "¿Cuántas manzanas recibe cada amigo?", Correct: ptr("4"), Points: 1},
			},
		},
		{
			ID: AssessmentIntegersID, AssignmentID: AssessmentAssignmentIntegersID,
			Title: AssessmentIntegersTitle, Description: "Sumas, restas y comparación de enteros.",
			MaxAttempts: ptr(1), DueDate: utc(2026, time.November, 25, 23),
			Questions: []questionDef{
				{Type: qMultipleChoice, Text: "¿Cuánto es -3 + 5?", Correct: ptr("2"), Options: []string{"2", "-8", "8"}, Points: 1},
				{Type: qMultipleChoice, Text: "¿Cuánto es -4 - 6?", Correct: ptr("-10"), Options: []string{"-10", "2", "-2"}, Points: 1},
				{Type: qMultipleChoice, Text: "¿Cuál es mayor: -7 o -2?", Correct: ptr("-2"), Options: []string{"-2", "-7"}, Points: 1},
			},
		},
	}
}

// givenAnswer es lo que sofia respondió a una pregunta de un intento entregado y
// cómo quedó tras la entrega y la revisión.
type givenAnswer struct {
	Answer       string
	ReviewStatus string
	IsCorrect    *bool
	Points       float64
}

type attemptDef struct {
	ID, AssessmentID string
	Started          time.Time
	SpentSeconds     int
	Feedback         *string
	Answers          []givenAnswer // en el orden de las preguntas
}

// Los textos de la revisión de E-4, que la HU-02.3 pinta en el resultado.
const (
	ReadingOpenReviewFeedback = "Identificaste la pregunta, pero falta decir qué datos usarías."
	ReadingAttemptFeedback    = "Buen trabajo, Sofía: lee dos veces el enunciado antes de responder."
)

// submittedAttempts son los dos intentos de sofia, tal como los dejan la entrega
// (usecase/attempt/submit.go) y la revisión de la docente. E-4: la de opción
// correcta (4 de 4), la verdadero/falso incorrecta (0 de 1), la abierta
// revisada con 1 de 2 y la corta cancelada (HU-IA.6: no suma puntos ni
// máximo): 5 de 7, 71,43 %. E-5: una de tres, 33,33 %.
func submittedAttempts() []attemptDef {
	return []attemptDef{
		{
			ID: AttemptReadingPassedID, AssessmentID: AssessmentReadingID,
			Started: utc(2026, time.November, 20, 15), SpentSeconds: 1080,
			Feedback: ptr(ReadingAttemptFeedback),
			Answers: []givenAnswer{
				{Answer: "División", ReviewStatus: "auto_graded", IsCorrect: ptr(true), Points: 4},
				{Answer: "true", ReviewStatus: "auto_graded", IsCorrect: ptr(false), Points: 0},
				{Answer: "Pregunta cuántas manzanas le tocan a cada amigo.", ReviewStatus: "reviewed", IsCorrect: ptr(false), Points: 1},
				{Answer: "cuatro manzanas cada uno", ReviewStatus: "cancelled", IsCorrect: ptr(false), Points: 0},
			},
		},
		{
			ID: AttemptIntegersFailedID, AssessmentID: AssessmentIntegersID,
			Started: utc(2026, time.November, 21, 16), SpentSeconds: 540,
			Answers: []givenAnswer{
				{Answer: "2", ReviewStatus: "auto_graded", IsCorrect: ptr(true), Points: 1},
				{Answer: "-2", ReviewStatus: "auto_graded", IsCorrect: ptr(false), Points: 0},
				{Answer: "-7", ReviewStatus: "auto_graded", IsCorrect: ptr(false), Points: 0},
			},
		},
	}
}

// buildStudentAssessments suma al mundo las cinco evaluaciones, sus preguntas,
// sus opciones, su asignación a Matemáticas de 5to A y los dos intentos de
// sofia con sus respuestas y la revisión de la abierta de E-4.
func buildStudentAssessments(w *World) {
	created := utc(2026, time.November, 16, 9)
	assigned := utc(2026, time.November, 16, 10)
	signer := id(MembershipTeacherFifthAID)
	questionsOf := map[string][]entities.Question{}

	qn, on := 0, 0
	for _, d := range studentAssessmentDefs() {
		w.Assessments = append(w.Assessments, entities.Assessment{
			ID: id(d.ID), SchoolID: id(SchoolSanIgnacioID), CreatedByUserID: id(TeacherUserID),
			SubjectID: id(SubjectMathID), Title: d.Title, Description: ptr(d.Description),
			SourceType: "manual", Status: "published", Purpose: "exam",
			QuestionsCount: len(d.Questions), PassThreshold: StudentAssessmentsPassingScore,
			PassingScore: StudentAssessmentsPassingScore, MaxAttempts: d.MaxAttempts,
			TimeLimitMinutes: d.TimeLimit, IsTimed: d.IsTimed, ShowCorrectAnswers: true,
			AvailableUntil: d.AvailableUntil, CreatedAt: created, UpdatedAt: created,
		})
		for i, q := range d.Questions {
			qn++
			question := entities.Question{
				ID: rangedID(rangeQuestion, qn), AssessmentID: id(d.ID), SortOrder: i + 1,
				QuestionText: q.Text, QuestionType: q.Type, CorrectAnswer: q.Correct, Points: q.Points,
				LLMPrepStatus: "none", CreatedAt: created, UpdatedAt: created,
			}
			w.Questions = append(w.Questions, question)
			questionsOf[d.ID] = append(questionsOf[d.ID], question)
			for j, text := range q.Options {
				on++
				w.QuestionOptions = append(w.QuestionOptions, entities.QuestionOption{
					ID: rangedID(rangeOption, on), QuestionID: question.ID, OptionText: text, SortOrder: j + 1,
					CreatedAt: created, UpdatedAt: created,
				})
			}
		}
		w.AssessmentAssignments = append(w.AssessmentAssignments, entities.AssessmentAssignment{
			ID: id(d.AssignmentID), AssessmentID: id(d.ID), SubjectOfferingID: id(OfferingMathID),
			AssignedByMembershipID: signer, DueDate: ptr(d.DueDate), AssignedAt: assigned,
			CreatedAt: assigned, UpdatedAt: assigned,
		})
	}

	an := 0
	for _, a := range submittedAttempts() {
		completed := a.Started.Add(time.Duration(a.SpentSeconds) * time.Second)
		reviewed := completed.Add(18 * time.Hour)
		var answers []entities.AssessmentAttemptAnswer
		for idx, given := range a.Answers {
			an++
			question := questionsOf[a.AssessmentID][idx]
			answer := entities.AssessmentAttemptAnswer{
				ID: rangedID(rangeAnswer, an), AttemptID: id(a.ID), QuestionIndex: idx,
				QuestionID: ptr(question.ID), StudentAnswer: ptr(given.Answer),
				ReviewStatus: given.ReviewStatus, IsCorrect: given.IsCorrect,
				PointsEarned: ptr(given.Points), MaxPoints: ptr(float64(question.Points)),
				CreatedAt: completed, UpdatedAt: completed,
			}
			if given.ReviewStatus == "reviewed" {
				answer.UpdatedAt = reviewed
				w.AttemptReviews = append(w.AttemptReviews, entities.AttemptReview{
					ID: id(AttemptReviewReadingOpenID), AttemptAnswerID: answer.ID,
					ReviewerMembershipID: signer, PointsAwarded: given.Points,
					Feedback: ptr(ReadingOpenReviewFeedback), ReviewSource: "teacher",
					CreatedAt: reviewed, UpdatedAt: reviewed,
				})
			}
			answers = append(answers, answer)
		}
		score, maxScore, pct := attemptScore(answers)
		updated := completed
		if a.Feedback != nil {
			updated = reviewed
		}
		w.AttemptAnswers = append(w.AttemptAnswers, answers...)
		w.Attempts = append(w.Attempts, entities.AssessmentAttempt{
			ID: id(a.ID), AssessmentID: id(a.AssessmentID), StudentMembershipID: id(MembershipStudentFifthAID),
			StartedAt: a.Started, CompletedAt: ptr(completed),
			Score: ptr(score), MaxScore: ptr(maxScore), Percentage: ptr(pct),
			TimeSpentSeconds: ptr(a.SpentSeconds), Status: "completed", TeacherFeedback: a.Feedback,
			CreatedAt: a.Started, UpdatedAt: updated,
		})
	}
}

// attemptScore es domain.ComputeScore de learning: suma puntos y máximos de las
// respuestas sin las canceladas, y el porcentaje a dos decimales, como lo
// guarda la columna decimal(5,2).
func attemptScore(answers []entities.AssessmentAttemptAnswer) (score, maxScore, pct float64) {
	for _, a := range answers {
		if a.ReviewStatus == "cancelled" {
			continue
		}
		if a.PointsEarned != nil {
			score += *a.PointsEarned
		}
		if a.MaxPoints != nil {
			maxScore += *a.MaxPoints
		}
	}
	if maxScore > 0 {
		pct = math.Round(score/maxScore*100*100) / 100
	}
	return score, maxScore, pct
}

// studentAssessmentIDs suma a out los ids de esta parte del mundo.
func (w World) studentAssessmentIDs(out map[string][]uuid.UUID) {
	for _, r := range w.Assessments {
		out["assessment"] = append(out["assessment"], r.ID)
	}
	for _, r := range w.Questions {
		out["question"] = append(out["question"], r.ID)
	}
	for _, r := range w.QuestionOptions {
		out["question_option"] = append(out["question_option"], r.ID)
	}
	for _, r := range w.AssessmentAssignments {
		out["assessment_assignment"] = append(out["assessment_assignment"], r.ID)
	}
	for _, r := range w.Attempts {
		out["attempt"] = append(out["attempt"], r.ID)
	}
	for _, r := range w.AttemptAnswers {
		out["attempt_answer"] = append(out["attempt_answer"], r.ID)
	}
	for _, r := range w.AttemptReviews {
		out["attempt_review"] = append(out["attempt_review"], r.ID)
	}
}

// writeStudentAssessments escribe esta parte del mundo en el orden de sus
// claves foráneas.
func writeStudentAssessments(tx *gorm.DB, w World) error {
	steps := []struct {
		name string
		fn   func() error
	}{
		{"evaluaciones", func() error { return insert(tx, w.Assessments) }},
		{"preguntas", func() error { return insert(tx, w.Questions) }},
		{"opciones", func() error { return insert(tx, w.QuestionOptions) }},
		{"asignaciones de evaluación", func() error { return insert(tx, w.AssessmentAssignments) }},
		{"intentos", func() error { return insert(tx, w.Attempts) }},
		{"respuestas", func() error { return insert(tx, w.AttemptAnswers) }},
		{"revisiones", func() error { return insert(tx, w.AttemptReviews) }},
	}
	for _, s := range steps {
		if err := s.fn(); err != nil {
			return fmt.Errorf("%s: %w", s.name, err)
		}
	}
	return nil
}

// validateStudentAssessments cruza las evaluaciones con su mundo:
//   - cada pregunta es de una evaluación que existe, y questions_count lo dice;
//   - el correct_answer va en la forma de su tipo: el texto de una opción
//     (multiple_choice), "true"/"false" (true_false) o un array JSON de textos
//     de opción (multiple_select);
//   - cada asignación apunta a una evaluación y a una oferta que existen;
//   - cada respuesta es de un intento que existe, a una pregunta de la
//     evaluación de ese intento, en su posición;
//   - el puntaje de cada intento es el que calcularía learning.
func validateStudentAssessments(w World) error {
	assessments := map[uuid.UUID]entities.Assessment{}
	for _, a := range w.Assessments {
		assessments[a.ID] = a
	}
	options := map[uuid.UUID][]string{}
	for _, o := range w.QuestionOptions {
		options[o.QuestionID] = append(options[o.QuestionID], o.OptionText)
	}
	ordered := map[uuid.UUID][]uuid.UUID{}
	for _, q := range w.Questions {
		if _, ok := assessments[q.AssessmentID]; !ok {
			return fmt.Errorf("pregunta %q: su evaluación %s no está en el mundo", q.QuestionText, q.AssessmentID)
		}
		if err := correctAnswerFits(q, options[q.ID]); err != nil {
			return fmt.Errorf("pregunta %q: %w", q.QuestionText, err)
		}
		ordered[q.AssessmentID] = append(ordered[q.AssessmentID], q.ID)
	}
	for _, a := range w.Assessments {
		if a.QuestionsCount != len(ordered[a.ID]) {
			return fmt.Errorf("evaluación %q: questions_count %d, pero tiene %d preguntas", a.Title, a.QuestionsCount, len(ordered[a.ID]))
		}
	}

	offerings := map[uuid.UUID]bool{}
	for _, o := range w.Offerings {
		offerings[o.ID] = true
	}
	for _, a := range w.AssessmentAssignments {
		if _, ok := assessments[a.AssessmentID]; !ok || !offerings[a.SubjectOfferingID] {
			return fmt.Errorf("asignación de evaluación %s: su evaluación o su oferta no están en el mundo", a.ID)
		}
	}

	attempts := map[uuid.UUID]entities.AssessmentAttempt{}
	for _, a := range w.Attempts {
		if _, ok := assessments[a.AssessmentID]; !ok {
			return fmt.Errorf("intento %s: su evaluación %s no está en el mundo", a.ID, a.AssessmentID)
		}
		attempts[a.ID] = a
	}
	answersOf := map[uuid.UUID][]entities.AssessmentAttemptAnswer{}
	for _, ans := range w.AttemptAnswers {
		attempt, ok := attempts[ans.AttemptID]
		if !ok {
			return fmt.Errorf("respuesta %s: su intento %s no está en el mundo", ans.ID, ans.AttemptID)
		}
		order := ordered[attempt.AssessmentID]
		if ans.QuestionID == nil || ans.QuestionIndex < 0 || ans.QuestionIndex >= len(order) || order[ans.QuestionIndex] != *ans.QuestionID {
			return fmt.Errorf("respuesta %s: su pregunta no es la %d de la evaluación de su intento", ans.ID, ans.QuestionIndex)
		}
		answersOf[ans.AttemptID] = append(answersOf[ans.AttemptID], ans)
	}
	for _, a := range w.Attempts {
		score, maxScore, pct := attemptScore(answersOf[a.ID])
		if a.Score == nil || a.MaxScore == nil || a.Percentage == nil ||
			*a.Score != score || *a.MaxScore != maxScore || *a.Percentage != pct {
			return fmt.Errorf("intento %s: su puntaje no es el de sus respuestas (%.2f de %.2f, %.2f %%)", a.ID, score, maxScore, pct)
		}
	}
	return nil
}

// correctAnswerFits dice si el correct_answer de una pregunta tiene la forma de
// su tipo (domain/scoring.go de learning) y cabe en sus opciones.
func correctAnswerFits(q entities.Question, options []string) error {
	has := func(text string) bool {
		for _, o := range options {
			if o == text {
				return true
			}
		}
		return false
	}
	switch q.QuestionType {
	case qMultipleChoice:
		if q.CorrectAnswer == nil || !has(*q.CorrectAnswer) {
			return fmt.Errorf("su respuesta correcta no es una de sus opciones %v", options)
		}
	case qTrueFalse:
		if q.CorrectAnswer == nil || (*q.CorrectAnswer != "true" && *q.CorrectAnswer != "false") {
			return fmt.Errorf("su respuesta correcta no es \"true\" ni \"false\"")
		}
	case qMultipleSelect:
		var texts []string
		if q.CorrectAnswer == nil || json.Unmarshal([]byte(*q.CorrectAnswer), &texts) != nil || len(texts) == 0 {
			return fmt.Errorf("su respuesta correcta no es un array JSON de textos")
		}
		for _, t := range texts {
			if !has(t) {
				return fmt.Errorf("su respuesta correcta %q no es una de sus opciones %v", t, options)
			}
		}
	case qShortAnswer:
		if q.CorrectAnswer == nil || *q.CorrectAnswer == "" {
			return fmt.Errorf("la corta no lleva respuesta esperada")
		}
	case qOpenEnded:
		return nil
	default:
		return fmt.Errorf("el tipo %q no es de assessment.question", q.QuestionType)
	}
	return nil
}
