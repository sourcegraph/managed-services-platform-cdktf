package datafusioninstance


type DataFusionInstanceMaintenancePolicyMaintenanceWindow struct {
	// recurring_time_window block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/data_fusion_instance#recurring_time_window DataFusionInstance#recurring_time_window}
	RecurringTimeWindow *DataFusionInstanceMaintenancePolicyMaintenanceWindowRecurringTimeWindow `field:"required" json:"recurringTimeWindow" yaml:"recurringTimeWindow"`
}

