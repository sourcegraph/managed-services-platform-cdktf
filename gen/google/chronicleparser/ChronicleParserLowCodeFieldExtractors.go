package chronicleparser


type ChronicleParserLowCodeFieldExtractors struct {
	// Whether to append repeated fields or not. When false, repeated fields will be replaced.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/chronicle_parser#append_repeated_fields ChronicleParser#append_repeated_fields}
	AppendRepeatedFields interface{} `field:"optional" json:"appendRepeatedFields" yaml:"appendRepeatedFields"`
	// extractors block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/chronicle_parser#extractors ChronicleParser#extractors}
	Extractors interface{} `field:"optional" json:"extractors" yaml:"extractors"`
	// Possible values: JSON CSV XML.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/chronicle_parser#log_format ChronicleParser#log_format}
	LogFormat *string `field:"optional" json:"logFormat" yaml:"logFormat"`
	// preprocess_config block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/chronicle_parser#preprocess_config ChronicleParser#preprocess_config}
	PreprocessConfig *ChronicleParserLowCodeFieldExtractorsPreprocessConfig `field:"optional" json:"preprocessConfig" yaml:"preprocessConfig"`
}

