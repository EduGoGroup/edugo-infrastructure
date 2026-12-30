package migrations_test

import "testing"

// TestAssessmentHasOnePassThreshold (AR-06.7): una sola nota de corte, obligatoria y sin
// valor por defecto.
func TestAssessmentHasOnePassThreshold(t *testing.T) {
	db := migratedPostgres(t)

	count := func(query string) (n int) {
		t.Helper()
		if err := db.QueryRow(query).Scan(&n); err != nil {
			t.Fatalf("%s: %v", query, err)
		}
		return n
	}
	if n := count(`SELECT count(*) FROM information_schema.columns WHERE table_schema = 'assessment'
		AND table_name = 'assessment' AND column_name IN ('passing_score', 'mongo_document_id')`); n != 0 {
		t.Errorf("columnas retiradas que siguen = %d", n)
	}
	if n := count(`SELECT count(*) FROM information_schema.columns WHERE table_schema = 'assessment'
		AND table_name = 'assessment' AND column_name = 'pass_threshold' AND is_nullable = 'NO' AND column_default IS NULL`); n != 1 {
		t.Error("pass_threshold tiene que ser obligatoria y sin valor por defecto")
	}
	if n := count(`SELECT count(*) FROM pg_indexes WHERE indexname = 'assessment_mongo_unique'`); n != 0 {
		t.Error("sigue el índice assessment_mongo_unique")
	}
	if checks := checkConstraints(t, db, "assessment.assessment"); len(checks) != 0 {
		t.Errorf("assessment.assessment no lleva CHECK, tiene %v", checks)
	}
}
