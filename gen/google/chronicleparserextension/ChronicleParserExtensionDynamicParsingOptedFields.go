package chronicleparserextension


type ChronicleParserExtensionDynamicParsingOptedFields struct {
	// Path of the log field.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/chronicle_parser_extension#path ChronicleParserExtension#path}
	Path *string `field:"optional" json:"path" yaml:"path"`
	// Sample value of the log field.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/chronicle_parser_extension#sample_value ChronicleParserExtension#sample_value}
	SampleValue *string `field:"optional" json:"sampleValue" yaml:"sampleValue"`
}

