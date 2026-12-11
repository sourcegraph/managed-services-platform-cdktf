package agenticapplicationsanalystagentpersona


type AgenticApplicationsAnalystAgentPersonaArtifactsConfigAuditTrailExportOptions struct {
	// If true, append the audit trail to the final response.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/agentic_applications_analyst_agent_persona#append_audit_trail AgenticApplicationsAnalystAgentPersona#append_audit_trail}
	AppendAuditTrail interface{} `field:"optional" json:"appendAuditTrail" yaml:"appendAuditTrail"`
	// If true, export the audit trail as a separate artifact.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/agentic_applications_analyst_agent_persona#export_audit_trail_artifact AgenticApplicationsAnalystAgentPersona#export_audit_trail_artifact}
	ExportAuditTrailArtifact interface{} `field:"optional" json:"exportAuditTrailArtifact" yaml:"exportAuditTrailArtifact"`
	// Format for audit trail export. Possible values: MARKDOWN HTML PDF.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/agentic_applications_analyst_agent_persona#export_format AgenticApplicationsAnalystAgentPersona#export_format}
	ExportFormat *string `field:"optional" json:"exportFormat" yaml:"exportFormat"`
}

