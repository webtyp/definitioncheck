package definitioncheck_test

import (
	"strings"
	"testing"

	"webtyp.com/definitioncheck"
	"webtyp.com/model"
)

func TestCheckRules_EncryptedTextPasses(t *testing.T) {
	f := model.Field{Name: "reason", Type: model.Text(), DB: &model.FieldDB{EncryptedOnDevice: true}}
	if err := definitioncheck.CheckRules(defWithFields(idField(), f)); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestCheckRules_EncryptedBlobPasses(t *testing.T) {
	f := model.Field{Name: "reason", Type: model.Blob(), DB: &model.FieldDB{EncryptedOnDevice: true}}
	if err := definitioncheck.CheckRules(defWithFields(idField(), f)); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestCheckRules_EncryptedMustBeTextOrBlob(t *testing.T) {
	f := model.Field{Name: "reason", Type: model.Int(), DB: &model.FieldDB{EncryptedOnDevice: true}}
	err := definitioncheck.CheckRules(defWithFields(idField(), f))
	if err == nil || !strings.Contains(err.Error(), "patient.reason") || !strings.Contains(err.Error(), "text or blob") {
		t.Fatalf("want error containing patient.reason and 'text or blob', got %v", err)
	}
}

func TestCheckRules_EncryptedNotTheKey(t *testing.T) {
	key := model.Field{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true, EncryptedOnDevice: true}}
	err := definitioncheck.CheckRules(defWithFields(key))
	if err == nil || !strings.Contains(err.Error(), "primary key") {
		t.Fatalf("want error containing 'primary key', got %v", err)
	}
}

func TestCheckRules_EncryptedNotUnique(t *testing.T) {
	f := model.Field{Name: "reason", Type: model.Text(), DB: &model.FieldDB{Unique: true, EncryptedOnDevice: true}}
	err := definitioncheck.CheckRules(defWithFields(idField(), f))
	if err == nil || !strings.Contains(err.Error(), "unique") {
		t.Fatalf("want error containing 'unique', got %v", err)
	}
}

func TestCheckRules_EncryptedNotAForeignKey(t *testing.T) {
	f := model.Field{Name: "reason", Type: model.Text(), Ref: &model.Definition{Name: "doctor"}, DB: &model.FieldDB{EncryptedOnDevice: true}}
	err := definitioncheck.CheckRules(defWithFields(idField(), f))
	if err == nil || !strings.Contains(err.Error(), "foreign key") {
		t.Fatalf("want error containing 'foreign key', got %v", err)
	}
}
