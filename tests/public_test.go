package definitioncheck

import (
	"testing"

	"webtyp.com/definitioncheck"
	"webtyp.com/model"
)

func TestCheckRules_ValidatesPublicVisibility(t *testing.T) {
	valid := model.Definition{
		Name:       "service",
		Allow:      model.Read,
		Rules:      model.Rules{Read: model.HaveNoBusinessRule},
		PublicKind: model.PublicService,
		Fields: model.Fields{
			{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}},
			{Name: "name", Type: model.Text(), PublicRole: model.PublicTitle},
			{Name: "cost", Type: model.Int()},
		},
	}
	if err := definitioncheck.CheckRules(valid); err != nil {
		t.Fatalf("valid public definition failed: %v", err)
	}

	encryptedPublic := model.Definition{
		Name:       "secret_service",
		Allow:      model.Read,
		Rules:      model.Rules{Read: model.HaveNoBusinessRule},
		PublicKind: model.PublicService,
		Fields: model.Fields{
			{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}},
			{Name: "notes", Type: model.Text(), DB: &model.FieldDB{EncryptedOnDevice: true}, PublicRole: model.PublicBody},
		},
	}
	if err := definitioncheck.CheckRules(encryptedPublic); err == nil {
		t.Fatal("expected error when EncryptedOnDevice field also declares PublicRole")
	}
}
