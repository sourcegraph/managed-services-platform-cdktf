package datafusioninstance


type DataFusionInstanceMaintenancePolicyMaintenanceWindowRecurringTimeWindow struct {
	// An RRULE with format RFC-5545 for how this window reccurs.
	//
	// They go on for the span of time between the start and end time. The only supported FREQ value is "WEEKLY". To have something repeat every weekday, use: "FREQ=WEEKLY;BYDAY=MO,TU,WE,TH,FR".
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/data_fusion_instance#recurrence DataFusionInstance#recurrence}
	Recurrence *string `field:"required" json:"recurrence" yaml:"recurrence"`
	// window block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/data_fusion_instance#window DataFusionInstance#window}
	Window *DataFusionInstanceMaintenancePolicyMaintenanceWindowRecurringTimeWindowWindow `field:"required" json:"window" yaml:"window"`
}

