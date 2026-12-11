package chroniclenativedashboard


type ChronicleNativeDashboardChartsChartLayout struct {
	// The number of columns the chart spans.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/chronicle_native_dashboard#span_x ChronicleNativeDashboard#span_x}
	SpanX *float64 `field:"required" json:"spanX" yaml:"spanX"`
	// The number of rows the chart spans.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/chronicle_native_dashboard#span_y ChronicleNativeDashboard#span_y}
	SpanY *float64 `field:"required" json:"spanY" yaml:"spanY"`
	// The starting X coordinate.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/chronicle_native_dashboard#start_x ChronicleNativeDashboard#start_x}
	StartX *float64 `field:"optional" json:"startX" yaml:"startX"`
	// The starting Y coordinate.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/chronicle_native_dashboard#start_y ChronicleNativeDashboard#start_y}
	StartY *float64 `field:"optional" json:"startY" yaml:"startY"`
}

