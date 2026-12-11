package agenticapplicationsanalystagentpersona


type AgenticApplicationsAnalystAgentPersonaSkillsReferences struct {
	// The content of the reference.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/agentic_applications_analyst_agent_persona#content AgenticApplicationsAnalystAgentPersona#content}
	Content *string `field:"required" json:"content" yaml:"content"`
	// The identifier of the reference within the skill. Use a descriptive string that reflects the reference's function.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/agentic_applications_analyst_agent_persona#reference_id AgenticApplicationsAnalystAgentPersona#reference_id}
	ReferenceId *string `field:"required" json:"referenceId" yaml:"referenceId"`
}

