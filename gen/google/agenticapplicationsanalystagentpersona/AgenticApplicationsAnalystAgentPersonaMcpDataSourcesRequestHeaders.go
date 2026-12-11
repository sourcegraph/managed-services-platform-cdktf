package agenticapplicationsanalystagentpersona


type AgenticApplicationsAnalystAgentPersonaMcpDataSourcesRequestHeaders struct {
	// The header name.
	//
	// Must be a valid HTTP field name (RFC 9110 token),
	// unique ignoring case within the data source, and not a header managed
	// by the agent (such as 'Authorization', 'Content-Type', 'mcp-session-id',
	// or the configured API key, session ID, or task ID headers).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/agentic_applications_analyst_agent_persona#header_name AgenticApplicationsAnalystAgentPersona#header_name}
	HeaderName *string `field:"required" json:"headerName" yaml:"headerName"`
	// A value the agent fills in for each request. Possible values: USER_ID.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/agentic_applications_analyst_agent_persona#dynamic_value AgenticApplicationsAnalystAgentPersona#dynamic_value}
	DynamicValue *string `field:"optional" json:"dynamicValue" yaml:"dynamicValue"`
	// A static value, sent as-is on every request.
	//
	// The value is stored and
	// returned in plain text, so do not use it for credentials.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/agentic_applications_analyst_agent_persona#value AgenticApplicationsAnalystAgentPersona#value}
	Value *string `field:"optional" json:"value" yaml:"value"`
}

