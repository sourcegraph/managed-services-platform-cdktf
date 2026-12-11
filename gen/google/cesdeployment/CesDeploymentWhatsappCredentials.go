package cesdeployment


type CesDeploymentWhatsappCredentials struct {
	// The Business Account ID to use for the phone number.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/ces_deployment#business_account_id CesDeployment#business_account_id}
	BusinessAccountId *string `field:"required" json:"businessAccountId" yaml:"businessAccountId"`
	// The phone number to register with WhatsApp.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/ces_deployment#phone_number CesDeployment#phone_number}
	PhoneNumber *string `field:"required" json:"phoneNumber" yaml:"phoneNumber"`
	// The WhatsApp Business Account ID.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/ces_deployment#waba_id CesDeployment#waba_id}
	WabaId *string `field:"required" json:"wabaId" yaml:"wabaId"`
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
	// The 6-digit PIN created by the user for two-step verification.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/ces_deployment#pin CesDeployment#pin}
	Pin *string `field:"optional" json:"pin" yaml:"pin"`
	// The 6-digit PIN created by the user for two-step verification.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/ces_deployment#pin_wo CesDeployment#pin_wo}
	PinWo *string `field:"optional" json:"pinWo" yaml:"pinWo"`
	// Triggers update of 'pin_wo' write-only.
	//
	// Increment this value when an update to 'pin_wo' is needed. For more info see [updating write-only arguments](/docs/providers/google/guides/using_write_only_arguments.html#updating-write-only-arguments)
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/ces_deployment#pin_wo_version CesDeployment#pin_wo_version}
	PinWoVersion *string `field:"optional" json:"pinWoVersion" yaml:"pinWoVersion"`
}

