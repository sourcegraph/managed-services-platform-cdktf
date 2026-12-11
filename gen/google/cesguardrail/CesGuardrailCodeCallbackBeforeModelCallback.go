package cesguardrail


type CesGuardrailCodeCallbackBeforeModelCallback struct {
	// The python code to execute for the callback.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/ces_guardrail#python_code CesGuardrail#python_code}
	PythonCode *string `field:"required" json:"pythonCode" yaml:"pythonCode"`
	// Human-readable description of the callback.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/ces_guardrail#description CesGuardrail#description}
	Description *string `field:"optional" json:"description" yaml:"description"`
	// Whether the callback is disabled. Disabled callbacks are ignored by the agent.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/ces_guardrail#disabled CesGuardrail#disabled}
	Disabled interface{} `field:"optional" json:"disabled" yaml:"disabled"`
	// If enabled, the callback will also be executed on intermediate model outputs.
	//
	// This setting only affects after model callback.
	// **ENABLE WITH CAUTION**. Typically after model callback only needs to be
	// executed after receiving all model responses. Enabling proactive execution
	// may have negative implication on the execution cost and latency, and
	// should only be enabled in rare situations.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/ces_guardrail#proactive_execution_enabled CesGuardrail#proactive_execution_enabled}
	ProactiveExecutionEnabled interface{} `field:"optional" json:"proactiveExecutionEnabled" yaml:"proactiveExecutionEnabled"`
}

