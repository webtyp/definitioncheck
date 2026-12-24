# Tests

| Test | Rule |
|---|---|
| [TestCheckRules_AllowedActionMustBeDeclared](../tests/rules_test.go) | CheckRules AllowedActionMustBeDeclared |
| [TestCheckRules_StaffAlsoDeletesNeedsItsOwnDeleteRule](../tests/rules_test.go) | StaffAlsoDeletes needs Delete in Allow with AddMyBusinessRule, the rule that says when the staff may delete |
| [TestCheckRules_DeclaredActionMustBeAllowed](../tests/rules_test.go) | CheckRules DeclaredActionMustBeAllowed |
| [TestCheckRules_CompleteDeclarationPasses](../tests/rules_test.go) | CheckRules CompleteDeclarationPasses |
| [TestCheckRules_NothingAllowedNeedsNoRules](../tests/rules_test.go) | CheckRules NothingAllowedNeedsNoRules |
| [TestCheckRules_WireModelOnlyReadsThroughItsRule](../tests/rules_test.go) | CheckRules WireModelOnlyReadsThroughItsRule |
| [TestCheckRules_MFAMustBeAllowed](../tests/rules_test.go) | CheckRules MFAMustBeAllowed |
| [TestCheckRules_AgentDeclarations](../tests/rules_test.go) | CheckRules: offered to agents ⊆ Allow, no MFA, AgentAsksFirst ⊆ offered, offered Delete asks first |
| [TestCheckRules_NestedListInATableIsRefused](../tests/nested_test.go) | An entity with a table cannot hold a model.Struct or model.StructSlice field: the database cannot store it |
| [TestCheckRules_NestedListInAReadModelPasses](../tests/nested_test.go) | A read model (no table) may nest |
| [TestCheckModule_Valid](../tests/module_test.go) | CheckModule Valid |
| [TestCheckModule_NameRequired](../tests/module_test.go) | CheckModule NameRequired |
| [TestCheckModule_EntityTwice](../tests/module_test.go) | CheckModule EntityTwice |
| [TestCheckModule_EntityRulesChecked](../tests/module_test.go) | CheckModule EntityRulesChecked |
| [TestCheckRules_RevisionOnAnIntFieldPasses](../tests/revision_test.go) | CheckRules RevisionOnAnIntFieldPasses |
| [TestCheckRules_RevisionMustBeAnInteger](../tests/revision_test.go) | CheckRules RevisionMustBeAnInteger |
| [TestCheckRules_OnlyOneRevision](../tests/revision_test.go) | CheckRules OnlyOneRevision |
| [TestCheckRules_RevisionCannotBeThePrimaryKey](../tests/revision_test.go) | CheckRules RevisionCannotBeThePrimaryKey |
| [TestCheckRules_NoRevisionIsFine](../tests/revision_test.go) | CheckRules NoRevisionIsFine |
| [TestRules_TextSearchNameIsReserved](../tests/rules_test.go) | A field named text_search is refused. |
| [TestRules_ListsOnlyAfterSearchNeedsRead](../tests/rules_test.go) | ListsOnlyAfterSearch without Read in Allow is refused. |
| [TestRules_OneRecordPerTenantNeedsCreateReadAndUpdate](../tests/rules_test.go) | OneRecordPerTenant without Create, Read and Update in Allow is refused; with them it passes. |
| [TestCheckRules_EncryptedTextPasses](../tests/encrypted_test.go) | EncryptedOnDevice on a text field passes |
| [TestCheckRules_EncryptedBlobPasses](../tests/encrypted_test.go) | EncryptedOnDevice on a blob field passes |
| [TestCheckRules_EncryptedMustBeTextOrBlob](../tests/encrypted_test.go) | EncryptedOnDevice on a non-text/blob field is refused |
| [TestCheckRules_EncryptedNotTheKey](../tests/encrypted_test.go) | EncryptedOnDevice on the primary key is refused |
| [TestCheckRules_EncryptedNotUnique](../tests/encrypted_test.go) | EncryptedOnDevice on a unique field is refused |
| [TestCheckRules_EncryptedNotAForeignKey](../tests/encrypted_test.go) | EncryptedOnDevice on a foreign key is refused |
| [TestCheckRules_IndexesValidPasses](../tests/indexes_test.go) | Valid Index declarations pass |
| [TestCheckRules_IndexNoFields](../tests/indexes_test.go) | An Index without fields is refused |
| [TestCheckRules_IndexUnknownField](../tests/indexes_test.go) | An Index naming an unknown field is refused |
| [TestCheckRules_IndexDuplicateField](../tests/indexes_test.go) | An Index repeating a field is refused |
| [TestCheckRules_IndexRepeated](../tests/indexes_test.go) | Two Indexes with the same fields are refused |
| [TestCheckRules_IndexNameTooLong](../tests/indexes_test.go) | An Index name longer than 63 characters is refused |
| [TestCheckRules_ValidatesPublicVisibility](../tests/public_test.go) | CheckRules enforces PublicKind/PublicRole consistency and rejects EncryptedOnDevice + PublicRole |
| [TestCheckRules_ChildShownInParentFormNeedsItsOwnReadRule](../tests/rules_test.go) | A ShownInParentForm child without its own Read rule (Search narrowing to the parent) is refused |
