package backupdrautoprotectionpolicy


type BackupDrAutoProtectionPolicyCriteriaMatchingConditionsLabelCondition struct {
	// The key of the label to match.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/backup_dr_auto_protection_policy#key BackupDrAutoProtectionPolicy#key}
	Key *string `field:"required" json:"key" yaml:"key"`
	// The values of the label to match.
	//
	// A resource matches the condition if its label
	// value is equal to any of the listed values. Currently, only one value is supported.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/backup_dr_auto_protection_policy#values BackupDrAutoProtectionPolicy#values}
	Values *[]*string `field:"required" json:"values" yaml:"values"`
}

