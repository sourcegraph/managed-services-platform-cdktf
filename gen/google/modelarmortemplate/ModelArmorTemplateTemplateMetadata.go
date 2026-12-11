package modelarmortemplate


type ModelArmorTemplateTemplateMetadata struct {
	// Indicates the custom error code set by the user to be returned to the end user if the LLM response trips Model Armor filters.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/model_armor_template#custom_llm_response_safety_error_code ModelArmorTemplate#custom_llm_response_safety_error_code}
	CustomLlmResponseSafetyErrorCode *float64 `field:"optional" json:"customLlmResponseSafetyErrorCode" yaml:"customLlmResponseSafetyErrorCode"`
	// Indicates the custom error message set by the user to be returned to the end user if the LLM response trips Model Armor filters.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/model_armor_template#custom_llm_response_safety_error_message ModelArmorTemplate#custom_llm_response_safety_error_message}
	CustomLlmResponseSafetyErrorMessage *string `field:"optional" json:"customLlmResponseSafetyErrorMessage" yaml:"customLlmResponseSafetyErrorMessage"`
	// Indicates the custom error code set by the user to be returned to the end user by the service extension if the prompt trips Model Armor filters.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/model_armor_template#custom_prompt_safety_error_code ModelArmorTemplate#custom_prompt_safety_error_code}
	CustomPromptSafetyErrorCode *float64 `field:"optional" json:"customPromptSafetyErrorCode" yaml:"customPromptSafetyErrorCode"`
	// Indicates the custom error message set by the user to be returned to the end user if the prompt trips Model Armor filters.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/model_armor_template#custom_prompt_safety_error_message ModelArmorTemplate#custom_prompt_safety_error_message}
	CustomPromptSafetyErrorMessage *string `field:"optional" json:"customPromptSafetyErrorMessage" yaml:"customPromptSafetyErrorMessage"`
	// Indicates whether the template is subject to data residency compliance.
	//
	// If
	// true (default for new templates), the template is subject to data residency
	// compliance. If false, the template bypasses data residency compliance
	// checks. If unset, the value is determined by the API; templates created
	// before data residency enforcement may report false.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/model_armor_template#data_residency_compliant ModelArmorTemplate#data_residency_compliant}
	DataResidencyCompliant interface{} `field:"optional" json:"dataResidencyCompliant" yaml:"dataResidencyCompliant"`
	// Possible values: INSPECT_ONLY INSPECT_AND_BLOCK.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/model_armor_template#enforcement_type ModelArmorTemplate#enforcement_type}
	EnforcementType *string `field:"optional" json:"enforcementType" yaml:"enforcementType"`
	// filter_version_selector block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/model_armor_template#filter_version_selector ModelArmorTemplate#filter_version_selector}
	FilterVersionSelector *ModelArmorTemplateTemplateMetadataFilterVersionSelector `field:"optional" json:"filterVersionSelector" yaml:"filterVersionSelector"`
	// If true, partial detector failures should be ignored.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/model_armor_template#ignore_partial_invocation_failures ModelArmorTemplate#ignore_partial_invocation_failures}
	IgnorePartialInvocationFailures interface{} `field:"optional" json:"ignorePartialInvocationFailures" yaml:"ignorePartialInvocationFailures"`
	// If true, log sanitize operations.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/model_armor_template#log_sanitize_operations ModelArmorTemplate#log_sanitize_operations}
	LogSanitizeOperations interface{} `field:"optional" json:"logSanitizeOperations" yaml:"logSanitizeOperations"`
	// If true, log template crud operations.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/model_armor_template#log_template_operations ModelArmorTemplate#log_template_operations}
	LogTemplateOperations interface{} `field:"optional" json:"logTemplateOperations" yaml:"logTemplateOperations"`
	// Specifies the modalities to scan.
	//
	// If empty, only text modality will be
	// scanned. Image screening is in Preview and is only supported in the 'us'
	// and 'eu' multi-regions; regional endpoints such as 'us-central1' do not
	// support it.
	// Possible values:
	// MODALITY_TEXT
	// MODALITY_IMAGE
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/model_armor_template#modalities ModelArmorTemplate#modalities}
	Modalities *[]*string `field:"optional" json:"modalities" yaml:"modalities"`
	// multi_language_detection block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/model_armor_template#multi_language_detection ModelArmorTemplate#multi_language_detection}
	MultiLanguageDetection *ModelArmorTemplateTemplateMetadataMultiLanguageDetection `field:"optional" json:"multiLanguageDetection" yaml:"multiLanguageDetection"`
}

