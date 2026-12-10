package definitioncheck

import (
	"webtyp.com/fmt"
	"webtyp.com/model"
)

const (
	errTextSearchReserved = "text_search is the column the framework keeps for search; rename the field: "
	errSearchFirstNoRead  = "ListsOnlyAfterSearch needs Read in Allow: "
	errRuleUndeclared     = "an allowed action must declare its rule (AddMyBusinessRule or HaveNoBusinessRule) in Rules; add it to Rules: "
	errRuleNotAllowed     = "Rules declares an action that Allow does not offer; add it to Allow or remove it from Rules: "
	errMFANotAllowed      = "MFA lists an action that Allow does not offer; add it to Allow or remove it from MFA: "
	errOfferedNotAllowed  = "OfferedToAgents lists an action that Allow does not offer; add it to Allow or remove it from OfferedToAgents: "
	errOfferedNeedsMFA    = "an agent cannot give a second factor, so an MFA action cannot be offered to agents; remove it from OfferedToAgents or from MFA: "
	errAsksNotOffered     = "AgentAsksFirst lists an action that OfferedToAgents does not offer; add it to OfferedToAgents or remove it from AgentAsksFirst: "
	errDeleteUnasked      = "deleting through an agent needs the person to confirm first; add model.Delete to AgentAsksFirst: "
	errWireRead           = "a Wire model has no table, so it can only allow Read, answered by its own rule (Rules: Read: model.AddMyBusinessRule): "
	errStaffDeleteNoRule  = "StaffAlsoDeletes needs Delete in Allow with its own rule (Rules: Delete: model.AddMyBusinessRule), which says when the staff may delete: "
	errRevisionKind       = "a Revision field must be an integer (model.Int()): "
	errRevisionTwice      = "an entity can have only one Revision field: "
	errRevisionKey        = "the primary key cannot be the Revision field: "
	errEncryptedKind      = "a field encrypted on the device must be text or blob: "
	errEncryptedKey       = "the primary key cannot be encrypted on the device (rows are found by it): "
	errEncryptedUnique    = "a unique field cannot be encrypted on the device (each seal differs, so uniqueness cannot be checked): "
	errEncryptedRef       = "a foreign key cannot be encrypted on the device (rows are joined by it): "
)

// CheckRules refuses a Definition whose Rules and Allow disagree: an allowed action with no rule, a rule for an action
// that is not allowed, an MFA action that is not allowed, an action offered to agents that is not allowed or needs MFA,
// an agent confirmation for an action not offered, an offered Delete the agent need not confirm, a StaffAlsoDeletes without its own Delete rule, or a Wire model that is not exactly Read with its own rule.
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
	if def.ListsOnlyAfterSearch && !def.Allow.Has(model.Read) {
		return fmt.Err(errSearchFirstNoRead + def.Name)
	}
	for _, f := range def.Fields {
		if f.Name == model.FieldTextSearch {
			return fmt.Err(errTextSearchReserved + def.Name + "." + f.Name)
		}
	}
	if err := checkRevision(def); err != nil {
		return err
	}
	return checkEncryptedOnDevice(def)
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
