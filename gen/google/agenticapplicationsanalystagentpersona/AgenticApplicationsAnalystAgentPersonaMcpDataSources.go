package agenticapplicationsanalystagentpersona


type AgenticApplicationsAnalystAgentPersonaMcpDataSources struct {
	// The description of the MCP agent.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/agentic_applications_analyst_agent_persona#description AgenticApplicationsAnalystAgentPersona#description}
	Description *string `field:"required" json:"description" yaml:"description"`
	// The display name of the MCP server.
	//
	// Must be no longer than 63 characters
	// and can only contain letters, numbers, spaces, underscores, and hyphens.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/agentic_applications_analyst_agent_persona#display_name AgenticApplicationsAnalystAgentPersona#display_name}
	DisplayName *string `field:"required" json:"displayName" yaml:"displayName"`
	// Whether this external data source is enabled for the current analysis.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/agentic_applications_analyst_agent_persona#enabled AgenticApplicationsAnalystAgentPersona#enabled}
	Enabled interface{} `field:"required" json:"enabled" yaml:"enabled"`
	// The URL of the MCP server.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/agentic_applications_analyst_agent_persona#server_url AgenticApplicationsAnalystAgentPersona#server_url}
	ServerUrl *string `field:"required" json:"serverUrl" yaml:"serverUrl"`
	// Input only. The API key of the MCP server.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/agentic_applications_analyst_agent_persona#api_key AgenticApplicationsAnalystAgentPersona#api_key}
	ApiKey *string `field:"optional" json:"apiKey" yaml:"apiKey"`
	// The HTTP header when the API key is passed in a request header (e.g. 'x-api-key', 'api-key', 'X-Auth-Token').
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/agentic_applications_analyst_agent_persona#api_key_header AgenticApplicationsAnalystAgentPersona#api_key_header}
	ApiKeyHeader *string `field:"optional" json:"apiKeyHeader" yaml:"apiKeyHeader"`
	// The API key parameter name.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/agentic_applications_analyst_agent_persona#api_key_name AgenticApplicationsAnalystAgentPersona#api_key_name}
	ApiKeyName *string `field:"optional" json:"apiKeyName" yaml:"apiKeyName"`
	// The client ID for authentication.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/agentic_applications_analyst_agent_persona#client_id AgenticApplicationsAnalystAgentPersona#client_id}
	ClientId *string `field:"optional" json:"clientId" yaml:"clientId"`
	// Input only. The client secret for authentication.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/agentic_applications_analyst_agent_persona#client_secret AgenticApplicationsAnalystAgentPersona#client_secret}
	ClientSecret *string `field:"optional" json:"clientSecret" yaml:"clientSecret"`
	// The URL to use for retrieving the OAuth token.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/agentic_applications_analyst_agent_persona#oauth_token_url AgenticApplicationsAnalystAgentPersona#oauth_token_url}
	OauthTokenUrl *string `field:"optional" json:"oauthTokenUrl" yaml:"oauthTokenUrl"`
	// The custom prompt for the MCP agent.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/agentic_applications_analyst_agent_persona#prompt AgenticApplicationsAnalystAgentPersona#prompt}
	Prompt *string `field:"optional" json:"prompt" yaml:"prompt"`
	// request_headers block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/agentic_applications_analyst_agent_persona#request_headers AgenticApplicationsAnalystAgentPersona#request_headers}
	RequestHeaders interface{} `field:"optional" json:"requestHeaders" yaml:"requestHeaders"`
	// The HTTP header name used to pass the agent session ID in MCP server requests (defaults to 'X-Session-Id' when unset).
	//
	// Must be a valid HTTP
	// header field name (RFC 9110 token).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/agentic_applications_analyst_agent_persona#session_id_header AgenticApplicationsAnalystAgentPersona#session_id_header}
	SessionIdHeader *string `field:"optional" json:"sessionIdHeader" yaml:"sessionIdHeader"`
	// The HTTP header name used to pass the agent task ID in MCP server requests (defaults to 'X-Task-Id' when unset).
	//
	// Must be a valid HTTP
	// header field name (RFC 9110 token).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/agentic_applications_analyst_agent_persona#task_id_header AgenticApplicationsAnalystAgentPersona#task_id_header}
	TaskIdHeader *string `field:"optional" json:"taskIdHeader" yaml:"taskIdHeader"`
}

