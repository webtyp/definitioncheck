package definitioncheck_test

import (
	"strings"
	"testing"
	"webtyp.com/definitioncheck"
	"webtyp.com/model"
)

func patientDef(allow model.Action, rules model.Rules) model.Definition {
	return model.Definition{Name: "patient", Allow: allow, Rules: rules,
		Fields: model.Fields{{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}}}}
}

func patientDefWire(allow model.Action, rules model.Rules) model.Definition {
	def := patientDef(allow, rules)
	def.Wire = true
	return def
}

func patientDefMFA(allow model.Action, rules model.Rules, mfa model.Action) model.Definition {
	def := patientDef(allow, rules)
	def.MFA = mfa
	return def
}

func TestCheckRules_AllowedActionMustBeDeclared(t *testing.T) {
	def := patientDef(model.Create|model.Update, model.Rules{Create: model.AddMyBusinessRule})
	err := definitioncheck.CheckRules(def)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	msg := err.Error()
	if !strings.Contains(msg, "patient") {
		t.Errorf("error %q does not contain 'patient'", msg)
	}
	if !strings.Contains(msg, "u") {
		t.Errorf("error %q does not contain 'u'", msg)
	}
}

func TestCheckRules_DeclaredActionMustBeAllowed(t *testing.T) {
	def := patientDef(model.Create, model.Rules{Create: model.HaveNoBusinessRule, Delete: model.AddMyBusinessRule})
	err := definitioncheck.CheckRules(def)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	msg := err.Error()
	if !strings.Contains(msg, "patient") {
		t.Errorf("error %q does not contain 'patient'", msg)
	}
	if !strings.Contains(msg, "d") {
		t.Errorf("error %q does not contain 'd'", msg)
	}
}

func TestCheckRules_CompleteDeclarationPasses(t *testing.T) {
	def := patientDef(model.Create|model.Read, model.Rules{Create: model.AddMyBusinessRule, Read: model.HaveNoBusinessRule})
	err := definitioncheck.CheckRules(def)
	if err != nil {
		t.Errorf("expected nil error, got %v", err)
	}
}

func TestCheckRules_NothingAllowedNeedsNoRules(t *testing.T) {
	def := patientDef(0, model.Rules{})
	err := definitioncheck.CheckRules(def)
	if err != nil {
		t.Errorf("expected nil error, got %v", err)
	}
}

func TestCheckRules_WireModelOnlyReadsThroughItsRule(t *testing.T) {
	def1 := patientDefWire(model.Read, model.Rules{Read: model.AddMyBusinessRule})
	if err := definitioncheck.CheckRules(def1); err != nil {
		t.Errorf("expected nil error for Wire Read/AddMyBusinessRule, got %v", err)
	}

	def2 := patientDefWire(model.Read, model.Rules{Read: model.HaveNoBusinessRule})
	err2 := definitioncheck.CheckRules(def2)
	if err2 == nil {
		t.Error("expected error for Wire Read/HaveNoBusinessRule")
	} else if !strings.Contains(err2.Error(), "patient") {
		t.Errorf("error %q does not contain 'patient'", err2.Error())
	}

	def3 := patientDefWire(model.Create, model.Rules{Create: model.AddMyBusinessRule})
	if err := definitioncheck.CheckRules(def3); err == nil {
		t.Error("expected error for Wire Create")
	}

	def4 := patientDefWire(0, model.Rules{})
	if err := definitioncheck.CheckRules(def4); err != nil {
		t.Errorf("expected nil error for Wire 0, got %v", err)
	}
}

func TestCheckRules_MFAMustBeAllowed(t *testing.T) {
	def1 := patientDefMFA(model.Create|model.Update, model.Rules{Create: model.HaveNoBusinessRule, Update: model.HaveNoBusinessRule}, model.Update)
	if err := definitioncheck.CheckRules(def1); err != nil {
		t.Errorf("expected nil error for MFA Update with Allow Create|Update, got %v", err)
	}

	def2 := patientDefMFA(model.Create, model.Rules{Create: model.HaveNoBusinessRule}, model.Update)
	err2 := definitioncheck.CheckRules(def2)
	if err2 == nil {
		t.Error("expected error for MFA Update with Allow Create")
	} else {
		msg := err2.Error()
		if !strings.Contains(msg, "patient") {
			t.Errorf("error %q does not contain 'patient'", msg)
		}
		if !strings.Contains(msg, "u") {
			t.Errorf("error %q does not contain 'u'", msg)
		}
	}

	def3 := patientDefMFA(model.Create, model.Rules{Create: model.HaveNoBusinessRule}, 0)
	if err := definitioncheck.CheckRules(def3); err != nil {
		t.Errorf("expected nil error for MFA 0, got %v", err)
	}
}

func TestRules_TextSearchNameIsReserved(t *testing.T) {
	def := model.Definition{Name: "patient", Allow: model.Read, Rules: model.Rules{Read: model.HaveNoBusinessRule},
		Fields: model.Fields{{Name: "text_search", Type: model.Text()}}}
	err := definitioncheck.CheckRules(def)
	want := "text_search is the column the framework keeps for search; rename the field: patient.text_search"
	if err == nil || err.Error() != want {
		t.Errorf("err = %v, want %q", err, want)
	}
}

func TestRules_ListsOnlyAfterSearchNeedsRead(t *testing.T) {
	def := model.Definition{Name: "patient", Allow: model.Create, Rules: model.Rules{Create: model.HaveNoBusinessRule}, ListsOnlyAfterSearch: true}
	err := definitioncheck.CheckRules(def)
	want := "ListsOnlyAfterSearch needs Read in Allow: patient"
	if err == nil || err.Error() != want {
		t.Errorf("err = %v, want %q", err, want)
	}
}

// The one record of a table must be possible to make, show and edit.
func TestRules_OneRecordPerTenantNeedsCreateReadAndUpdate(t *testing.T) {
	def := model.Definition{Name: "settings", Allow: model.Create | model.Read,
		Rules: model.Rules{Create: model.HaveNoBusinessRule, Read: model.HaveNoBusinessRule}, OneRecordPerTenant: true}
	err := definitioncheck.CheckRules(def)
	want := "OneRecordPerTenant needs Create, Read and Update in Allow, so the one record can be made, shown and edited: settings"
	if err == nil || err.Error() != want {
		t.Errorf("err = %v, want %q", err, want)
	}
	def.Allow |= model.Update
	def.Rules.Update = model.HaveNoBusinessRule
	if err := definitioncheck.CheckRules(def); err != nil {
		t.Errorf("Create, Read and Update allowed: %v", err)
	}
}

func TestCheckRules_AgentDeclarations(t *testing.T) {
	cases := []struct {
		name               string
		allow              model.Action
		offered, asks, mfa model.Action
		wantErr            string // "" = must pass
	}{
		{"nothing offered passes", model.AllActions, 0, 0, 0, ""},
		{"all offered, delete asks first", model.AllActions, model.AllActions, model.Delete, 0, ""},
		{"offered must be allowed", model.Read, model.Read | model.Update, 0, 0, "Allow does not offer"},
		{"offered cannot need MFA", model.AllActions, model.Update, 0, model.Update, "cannot give a second factor"},
		{"asks first must be offered", model.AllActions, model.Read, model.Update, 0, "OfferedToAgents does not offer"},
		{"offered delete must ask first", model.AllActions, model.Read | model.Delete, 0, 0, "add model.Delete to AgentAsksFirst"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			def := patientDef(c.allow, model.Rules{})
			def.OfferedToAgents, def.AgentAsksFirst, def.MFA = c.offered, c.asks, c.mfa
			for _, a := range [...]model.Action{model.Create, model.Read, model.Update, model.Delete} {
				if c.allow.Has(a) {
					setRule(&def.Rules, a)
				}
			}
			err := definitioncheck.CheckRules(def)
			if c.wantErr == "" {
				if err != nil {
					t.Fatalf("expected nil, got %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", c.wantErr)
			}
			if msg := err.Error(); !strings.Contains(msg, c.wantErr) || !strings.Contains(msg, "patient") {
				t.Errorf("error %q must contain %q and the model name", msg, c.wantErr)
			}
		})
	}
}

func setRule(r *model.Rules, a model.Action) {
	switch a {
	case model.Create:
		r.Create = model.HaveNoBusinessRule
	case model.Read:
		r.Read = model.HaveNoBusinessRule
	case model.Update:
		r.Update = model.HaveNoBusinessRule
	case model.Delete:
		r.Delete = model.HaveNoBusinessRule
	}
}

func TestCheckRules_StaffAlsoDeletesNeedsItsOwnDeleteRule(t *testing.T) {
	ok := patientDef(model.Read|model.Delete, model.Rules{Read: model.HaveNoBusinessRule, Delete: model.AddMyBusinessRule})
	ok.StaffAlsoDeletes = true
	if err := definitioncheck.CheckRules(ok); err != nil {
		t.Fatalf("Delete with its own rule: want nil, got %v", err)
	}
	noRule := patientDef(model.Read|model.Delete, model.Rules{Read: model.HaveNoBusinessRule, Delete: model.HaveNoBusinessRule})
	noRule.StaffAlsoDeletes = true
	if err := definitioncheck.CheckRules(noRule); err == nil || !strings.Contains(err.Error(), "StaffAlsoDeletes") {
		t.Fatalf("Delete without its own rule: want the StaffAlsoDeletes error, got %v", err)
	}
	noDelete := patientDef(model.Read, model.Rules{Read: model.HaveNoBusinessRule})
	noDelete.StaffAlsoDeletes = true
	if err := definitioncheck.CheckRules(noDelete); err == nil || !strings.Contains(err.Error(), "StaffAlsoDeletes") {
		t.Fatalf("no Delete in Allow: want the StaffAlsoDeletes error, got %v", err)
	}
}

// A child listed in its parent's form whose reads have no rule of their own showed, under every parent, the rows of
// all parents: crud narrows a read to one parent only through the entity's Search.
func TestCheckRules_ChildShownInParentFormNeedsItsOwnReadRule(t *testing.T) {
	photoDef := func(read model.RuleMode) model.Definition {
		def := patientDef(model.Read, model.Rules{Read: read})
		def.Name = "photo"
		def.Fields = append(def.Fields, model.Field{Name: "section_id", Type: model.Text(), Ref: &model.Definition{Name: "section"}, ShownInParentForm: true})
		return def
	}
	if err := definitioncheck.CheckRules(photoDef(model.AddMyBusinessRule)); err != nil {
		t.Fatalf("child with its own Read rule: want nil, got %v", err)
	}
	if err := definitioncheck.CheckRules(photoDef(model.HaveNoBusinessRule)); err == nil || !strings.Contains(err.Error(), "photo.section_id") {
		t.Fatalf("child without its own Read rule: want the error naming photo.section_id, got %v", err)
	}
}
