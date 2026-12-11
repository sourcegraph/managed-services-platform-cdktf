package cesdeployment


type CesDeploymentInstagramCredentials struct {
	// The Meta auth code provided by the embedded signup flow.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/ces_deployment#auth_code CesDeployment#auth_code}
	AuthCode *string `field:"optional" json:"authCode" yaml:"authCode"`
	// The Meta auth code provided by the embedded signup flow.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/ces_deployment#auth_code_wo CesDeployment#auth_code_wo}
	AuthCodeWo *string `field:"optional" json:"authCodeWo" yaml:"authCodeWo"`
	// Triggers update of 'auth_code_wo' write-only.
	//
	// Increment this value when an update to 'auth_code_wo' is needed. For more info see [updating write-only arguments](/docs/providers/google/guides/using_write_only_arguments.html#updating-write-only-arguments)
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/ces_deployment#auth_code_wo_version CesDeployment#auth_code_wo_version}
	AuthCodeWoVersion *string `field:"optional" json:"authCodeWoVersion" yaml:"authCodeWoVersion"`
	// The Conversation Profile ID to use for the deployment.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/ces_deployment#conversation_profile_id CesDeployment#conversation_profile_id}
	ConversationProfileId *string `field:"optional" json:"conversationProfileId" yaml:"conversationProfileId"`
}

