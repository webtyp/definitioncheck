package definitioncheck_test

import (
	"strings"
	"testing"

	"webtyp.com/definitioncheck"
	"webtyp.com/model"
)

func TestCheckRules_IndexesValidPasses(t *testing.T) {
	def := defWithFields(
		idField(),
		model.Field{Name: "tenant_id", Type: model.Text()},
		model.Field{Name: "rut", Type: model.Text()},
	)
	def.Indexes = []model.Index{{Fields: []string{"tenant_id", "rut"}}}
	if err := definitioncheck.CheckRules(def); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestCheckRules_IndexNoFields(t *testing.T) {
	def := defWithFields(idField())
	def.Indexes = []model.Index{{Fields: nil}}
	err := definitioncheck.CheckRules(def)
	if err == nil || !strings.Contains(err.Error(), "at least one field") || !strings.Contains(err.Error(), "patient") {
		t.Fatalf("want error containing 'at least one field' and 'patient', got %v", err)
	}
}

func TestCheckRules_IndexUnknownField(t *testing.T) {
	def := defWithFields(idField())
	def.Indexes = []model.Index{{Fields: []string{"missing"}}}
	err := definitioncheck.CheckRules(def)
	if err == nil || !strings.Contains(err.Error(), "patient.missing") {
		t.Fatalf("want error containing 'patient.missing', got %v", err)
	}
}

func TestCheckRules_IndexDuplicateField(t *testing.T) {
	def := defWithFields(idField(), model.Field{Name: "rut", Type: model.Text()})
	def.Indexes = []model.Index{{Fields: []string{"rut", "rut"}}}
	err := definitioncheck.CheckRules(def)
	if err == nil || !strings.Contains(err.Error(), "repeats a field") || !strings.Contains(err.Error(), "patient.rut") {
		t.Fatalf("want error containing 'repeats a field' and 'patient.rut', got %v", err)
	}
}

func TestCheckRules_IndexRepeated(t *testing.T) {
	def := defWithFields(
		idField(),
		model.Field{Name: "tenant_id", Type: model.Text()},
		model.Field{Name: "rut", Type: model.Text()},
	)
	def.Indexes = []model.Index{
		{Fields: []string{"tenant_id", "rut"}},
		{Fields: []string{"tenant_id", "rut"}, Unique: true},
	}
	err := definitioncheck.CheckRules(def)
	if err == nil || !strings.Contains(err.Error(), "same fields") || !strings.Contains(err.Error(), "patient") {
		t.Fatalf("want error containing 'same fields' and 'patient', got %v", err)
	}
}

func TestCheckRules_IndexNameTooLong(t *testing.T) {
	longField := "very_long_column_name_exceeding_sixty_three_chars_for_postgres"
	def := defWithFields(idField(), model.Field{Name: longField, Type: model.Text()})
	def.Indexes = []model.Index{{Fields: []string{longField}}}
	err := definitioncheck.CheckRules(def)
	if err == nil || !strings.Contains(err.Error(), "63 characters") || !strings.Contains(err.Error(), model.IndexName("patient", def.Indexes[0])) {
		t.Fatalf("want error containing '63 characters' and index name, got %v", err)
	}
}
