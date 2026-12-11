package googlevertexaireasoningengine


type GoogleVertexAiReasoningEngineContextSpecMemoryBankConfigCustomizationConfigs struct {
	// consolidation_config block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_vertex_ai_reasoning_engine#consolidation_config GoogleVertexAiReasoningEngine#consolidation_config}
	ConsolidationConfig *GoogleVertexAiReasoningEngineContextSpecMemoryBankConfigCustomizationConfigsConsolidationConfig `field:"optional" json:"consolidationConfig" yaml:"consolidationConfig"`
	// Indicates whether natural language memory generation should be disabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_vertex_ai_reasoning_engine#disable_natural_language_memories GoogleVertexAiReasoningEngine#disable_natural_language_memories}
	DisableNaturalLanguageMemories interface{} `field:"optional" json:"disableNaturalLanguageMemories" yaml:"disableNaturalLanguageMemories"`
	// Optional. Generate memories in the third person if set to true.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_vertex_ai_reasoning_engine#enable_third_person_memories GoogleVertexAiReasoningEngine#enable_third_person_memories}
	EnableThirdPersonMemories interface{} `field:"optional" json:"enableThirdPersonMemories" yaml:"enableThirdPersonMemories"`
	// generate_memories_examples block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_vertex_ai_reasoning_engine#generate_memories_examples GoogleVertexAiReasoningEngine#generate_memories_examples}
	GenerateMemoriesExamples interface{} `field:"optional" json:"generateMemoriesExamples" yaml:"generateMemoriesExamples"`
	// memory_topics block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_vertex_ai_reasoning_engine#memory_topics GoogleVertexAiReasoningEngine#memory_topics}
	MemoryTopics interface{} `field:"optional" json:"memoryTopics" yaml:"memoryTopics"`
	// Optional. List of scope keys that this customization config applies to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_vertex_ai_reasoning_engine#scope_keys GoogleVertexAiReasoningEngine#scope_keys}
	ScopeKeys *[]*string `field:"optional" json:"scopeKeys" yaml:"scopeKeys"`
}

