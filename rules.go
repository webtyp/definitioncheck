package definitioncheck

import (
	"webtyp.com/fmt"
	"webtyp.com/model"
)

const (
	errTextSearchReserved  = "text_search is the column the framework keeps for search; rename the field: "
	errSearchFirstNoRead   = "ListsOnlyAfterSearch needs Read in Allow: "
	errOneRecordNoEdit     = "OneRecordPerTenant needs Create, Read and Update in Allow, so the one record can be made, shown and edited: "
	errRuleUndeclared      = "an allowed action must declare its rule (AddMyBusinessRule or HaveNoBusinessRule) in Rules; add it to Rules: "
	errRuleNotAllowed      = "Rules declares an action that Allow does not offer; add it to Allow or remove it from Rules: "
	errMFANotAllowed       = "MFA lists an action that Allow does not offer; add it to Allow or remove it from MFA: "
	errOfferedNotAllowed   = "OfferedToAgents lists an action that Allow does not offer; add it to Allow or remove it from OfferedToAgents: "
	errOfferedNeedsMFA     = "an agent cannot give a second factor, so an MFA action cannot be offered to agents; remove it from OfferedToAgents or from MFA: "
	errAsksNotOffered      = "AgentAsksFirst lists an action that OfferedToAgents does not offer; add it to OfferedToAgents or remove it from AgentAsksFirst: "
	errDeleteUnasked       = "deleting through an agent needs the person to confirm first; add model.Delete to AgentAsksFirst: "
	errWireRead            = "a Wire model has no table, so it can only allow Read, answered by its own rule (Rules: Read: model.AddMyBusinessRule): "
	errStaffDeleteNoRule   = "StaffAlsoDeletes needs Delete in Allow with its own rule (Rules: Delete: model.AddMyBusinessRule), which says when the staff may delete: "
	errChildReadNoRule     = "a field ShownInParentForm lists this table's rows inside the parent's form, but crud narrows a read to one parent only through the entity's own Search rule; set Rules: Read: model.AddMyBusinessRule and return storage.Eq(<field>, filter.<Field>) in Search, or every parent shows the rows of all: "
	errRevisionKind        = "a Revision field must be an integer (model.Int()): "
	errRevisionTwice       = "an entity can have only one Revision field: "
	errRevisionKey         = "the primary key cannot be the Revision field: "
	errEncryptedKind       = "a field encrypted on the device must be text or blob: "
	errEncryptedKey        = "the primary key cannot be encrypted on the device (rows are found by it): "
	errEncryptedUnique     = "a unique field cannot be encrypted on the device (each seal differs, so uniqueness cannot be checked): "
	errEncryptedRef        = "a foreign key cannot be encrypted on the device (rows are joined by it): "
	errIndexNoFields       = "an Index needs at least one field: "
	errIndexUnknownField   = "an Index names a field the Definition does not have: "
	errIndexDuplicateField = "an Index repeats a field: "
	errIndexRepeated       = "two Indexes have the same fields: "
	errIndexNameTooLong    = "an Index name is longer than 63 characters (PostgreSQL's limit), use fewer fields: "
	maxIndexNameLen        = 63
	errNestedInTable       = "a table column holds one value: a nested struct or list cannot be stored; keep it out of the stored entity (send one row per item, or a child table with a foreign key): "
	indexFieldCommaSep     = ", "
)

// CheckRules refuses a Definition whose Rules and Allow disagree: an allowed action with no rule, a rule for an action
// that is not allowed, an MFA action that is not allowed, an action offered to agents that is not allowed or needs MFA,
// an agent confirmation for an action not offered, an offered Delete the agent need not confirm, a StaffAlsoDeletes without its own Delete rule, a child shown in its
// parent's form whose reads are not narrowed by its own Read rule, or a Wire model that is not exactly Read with its own rule.
// It names the model and the actions (as CRUD letters).
//
//	if err := definitioncheck.CheckRules(PatientModel); err != nil { return err }
func CheckRules(def model.Definition) error {
	var undeclared, orphan model.Action
	for _, a := range [...]model.Action{model.Create, model.Read, model.Update, model.Delete} {
		declared := def.Rules.Of(a) != 0
		allowed := def.Allow.Has(a)
		if allowed && !declared {
			undeclared |= a
		}
		if declared && !allowed {
			orphan |= a
		}
	}
	if undeclared != 0 {
		return fmt.Err(errRuleUndeclared, def.Name+" ("+undeclared.String()+")")
	}
	if orphan != 0 {
		return fmt.Err(errRuleNotAllowed, def.Name+" ("+orphan.String()+")")
	}
	if extra := def.MFA &^ def.Allow; extra != 0 {
		return fmt.Err(errMFANotAllowed, def.Name+" ("+extra.String()+")")
	}
	if err := checkAgents(def); err != nil {
		return err
	}
	if def.Wire && def.Allow != 0 && (def.Allow != model.Read || def.Rules.Read != model.AddMyBusinessRule) {
		return fmt.Err(errWireRead, def.Name)
	}
	if def.StaffAlsoDeletes && (!def.Allow.Has(model.Delete) || def.Rules.Delete != model.AddMyBusinessRule) {
		return fmt.Err(errStaffDeleteNoRule + def.Name)
	}
	if err := checkChildRead(def); err != nil {
		return err
	}
	if def.ListsOnlyAfterSearch && !def.Allow.Has(model.Read) {
		return fmt.Err(errSearchFirstNoRead + def.Name)
	}
	if def.OneRecordPerTenant && !def.Allow.Has(model.Create|model.Read|model.Update) {
		return fmt.Err(errOneRecordNoEdit + def.Name)
	}
	for _, f := range def.Fields {
		if f.Name == model.FieldTextSearch {
			return fmt.Err(errTextSearchReserved + def.Name + "." + f.Name)
		}
	}
	if err := checkRevision(def); err != nil {
		return err
	}
	if err := checkEncryptedOnDevice(def); err != nil {
		return err
	}
	if err := checkNestedInTable(def); err != nil {
		return err
	}
	if err := model.ValidatePublic(def); err != nil {
		return err
	}
	return checkIndexes(def)
}

// checkAgents refuses an OfferedToAgents or AgentAsksFirst that disagrees with Allow, MFA or each other.
func checkAgents(def model.Definition) error {
	if extra := def.OfferedToAgents &^ def.Allow; extra != 0 {
		return fmt.Err(errOfferedNotAllowed, def.Name+" ("+extra.String()+")")
	}
	if both := def.OfferedToAgents & def.MFA; both != 0 {
		return fmt.Err(errOfferedNeedsMFA, def.Name+" ("+both.String()+")")
	}
	if extra := def.AgentAsksFirst &^ def.OfferedToAgents; extra != 0 {
		return fmt.Err(errAsksNotOffered, def.Name+" ("+extra.String()+")")
	}
	if def.OfferedToAgents.Has(model.Delete) && !def.AgentAsksFirst.Has(model.Delete) {
		return fmt.Err(errDeleteUnasked, def.Name)
	}
	return nil
}

// checkChildRead refuses a ShownInParentForm field on an entity whose reads have no rule of their own: crud applies
// the parent's id the form sends only through the entity's Search, so without one each parent lists every row of
// the table, and nothing fails (a test with one parent passes).
func checkChildRead(def model.Definition) error {
	if def.Rules.Read == model.AddMyBusinessRule {
		return nil
	}
	for _, f := range def.Fields {
		if f.ShownInParentForm {
			return fmt.Err(errChildReadNoRule, def.Name+"."+f.Name)
		}
	}
	return nil
}

// checkRevision refuses a Revision field that is not an integer, a second one, or one that is the primary key.
func checkRevision(def model.Definition) error {
	found := 0
	for _, f := range def.Fields {
		if !f.IsRevision() {
			continue
		}
		found++
		if f.Type.Storage() != model.FieldInt {
			return fmt.Err(errRevisionKind + def.Name + "." + f.Name)
		}
		if f.IsPK() {
			return fmt.Err(errRevisionKey + def.Name + "." + f.Name)
		}
		if found > 1 {
			return fmt.Err(errRevisionTwice + def.Name)
		}
	}
	return nil
}

// checkEncryptedOnDevice refuses EncryptedOnDevice on a field that is not text or blob, the key, a unique field or a
// foreign key.
func checkEncryptedOnDevice(def model.Definition) error {
	for _, f := range def.Fields {
		if !f.IsEncryptedOnDevice() {
			continue
		}
		name := def.Name + "." + f.Name
		switch {
		case f.Type.Storage() != model.FieldText && f.Type.Storage() != model.FieldBlob:
			return fmt.Err(errEncryptedKind + name)
		case f.IsPK():
			return fmt.Err(errEncryptedKey + name)
		case f.IsUnique():
			return fmt.Err(errEncryptedUnique + name)
		case f.Ref != nil:
			return fmt.Err(errEncryptedRef + name)
		}
	}
	return nil
}

// checkNestedInTable refuses a model.Struct or model.StructSlice field in an entity with a table (a field with DB, not
// Wire): the database driver cannot store it and the write fails only in production, with an internal error (the
// in-memory store of the tests accepts it). Read models and Wire messages may nest.
func checkNestedInTable(def model.Definition) error {
	if def.Wire || !hasTable(def) {
		return nil
	}
	for _, f := range def.Fields {
		if f.Type == nil {
			continue
		}
		if st := f.Type.Storage(); st == model.FieldStruct || st == model.FieldStructSlice {
			return fmt.Err(errNestedInTable + def.Name + "." + f.Name)
		}
	}
	return nil
}

// hasTable reports whether the Definition is stored: some field declares DB (its key), as definitionc decides.
func hasTable(def model.Definition) bool {
	for _, f := range def.Fields {
		if f.DB != nil {
			return true
		}
	}
	return false
}

// checkIndexes refuses empty, unknown, duplicate-field, repeated, or over-63-char index declarations.
func checkIndexes(def model.Definition) error {
	for i, ix := range def.Indexes {
		if len(ix.Fields) == 0 {
			return fmt.Err(errIndexNoFields + def.Name)
		}
		for j, col := range ix.Fields {
			if _, ok := def.Field(col); !ok {
				return fmt.Err(errIndexUnknownField + def.Name + "." + col)
			}
			for k := 0; k < j; k++ {
				if ix.Fields[k] == col {
					return fmt.Err(errIndexDuplicateField + def.Name + "." + col)
				}
			}
		}
		for p := 0; p < i; p++ {
			if sameStringSlice(def.Indexes[p].Fields, ix.Fields) {
				return fmt.Err(errIndexRepeated + def.Name + " (" + fmt.JoinSlice(ix.Fields, indexFieldCommaSep) + ")")
			}
		}
		if name := model.IndexName(def.Name, ix); len(name) > maxIndexNameLen {
			return fmt.Err(errIndexNameTooLong + name)
		}
	}
	return nil
}

func sameStringSlice(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
