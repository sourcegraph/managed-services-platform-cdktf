package networksecurityfirewallendpoint


type NetworkSecurityFirewallEndpointWildfireSettingsWildfireInlineCloudAnalysisSettings struct {
	// The maximum duration for which the firewall endpoint holds a file while waiting for an inline cloud analysis verdict before taking the configured timeout action (1ms to 240000ms, default 30000ms).
	//
	// A duration in seconds with up to nine fractional digits, ending with 's'.
	// Example: "30s".
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/network_security_firewall_endpoint#max_analysis_duration NetworkSecurityFirewallEndpoint#max_analysis_duration}
	MaxAnalysisDuration *string `field:"optional" json:"maxAnalysisDuration" yaml:"maxAnalysisDuration"`
	// Indicates whether logging is disabled when a WildFire inline cloud analysis submission times out.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/network_security_firewall_endpoint#submission_timeout_logging_disabled NetworkSecurityFirewallEndpoint#submission_timeout_logging_disabled}
	SubmissionTimeoutLoggingDisabled interface{} `field:"optional" json:"submissionTimeoutLoggingDisabled" yaml:"submissionTimeoutLoggingDisabled"`
	// The action to take when WildFire inline cloud analysis times out. Possible values: ["ALLOW", "DENY"].
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/network_security_firewall_endpoint#timeout_action NetworkSecurityFirewallEndpoint#timeout_action}
	TimeoutAction *string `field:"optional" json:"timeoutAction" yaml:"timeoutAction"`
}

