package googlecestool


type GoogleCesToolToolFakeConfigCodeBlock struct {
	// Python code which will be invoked in tool fake mode.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_ces_tool#python_code GoogleCesTool#python_code}
	PythonCode *string `field:"required" json:"pythonCode" yaml:"pythonCode"`
}

