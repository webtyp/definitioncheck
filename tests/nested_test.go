package definitioncheck_test

import (
	"strings"
	"testing"

	"webtyp.com/definitioncheck"
	"webtyp.com/model"
)

var itemModel = model.Definition{Name: "item", Wire: true, Fields: model.Fields{{Name: "sku", Type: model.Text()}}}

func itemsField() model.Field {
	return model.Field{Name: "items", Type: model.StructSlice(&itemModel)}
}

// A list inside a stored row reached Postgres and failed with an internal error (appointment_booking reservation_move).
func TestCheckRules_NestedListInATableIsRefused(t *testing.T) {
	err := definitioncheck.CheckRules(defWithFields(idField(), itemsField()))
	if err == nil || !strings.Contains(err.Error(), "patient.items") {
		t.Fatalf("a list in a table must be refused naming the field, got %v", err)
	}
}

func TestCheckRules_NestedListInAReadModelPasses(t *testing.T) {
	def := model.Definition{
		Name: "proposal", Allow: model.Read, Rules: model.Rules{Read: model.AddMyBusinessRule},
		Fields: model.Fields{{Name: "day", Type: model.Text()}, itemsField()},
	}
	if err := definitioncheck.CheckRules(def); err != nil {
		t.Fatalf("a read model without a table may nest, got %v", err)
	}
}
