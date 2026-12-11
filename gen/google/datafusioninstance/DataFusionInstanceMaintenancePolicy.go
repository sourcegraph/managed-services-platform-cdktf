package datafusioninstance


type DataFusionInstanceMaintenancePolicy struct {
	// maintenance_window block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/data_fusion_instance#maintenance_window DataFusionInstance#maintenance_window}
	MaintenanceWindow *DataFusionInstanceMaintenancePolicyMaintenanceWindow `field:"optional" json:"maintenanceWindow" yaml:"maintenanceWindow"`
}

