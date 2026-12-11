package chronicledataexport

import (
	"github.com/hashicorp/terraform-cdk-go/cdktf"
)

type ChronicleDataExportConfig struct {
	// Experimental.
	Connection interface{} `field:"optional" json:"connection" yaml:"connection"`
	// Experimental.
	Count interface{} `field:"optional" json:"count" yaml:"count"`
	// Experimental.
	DependsOn *[]cdktf.ITerraformDependable `field:"optional" json:"dependsOn" yaml:"dependsOn"`
	// Experimental.
	ForEach cdktf.ITerraformIterator `field:"optional" json:"forEach" yaml:"forEach"`
	// Experimental.
	Lifecycle *cdktf.TerraformResourceLifecycle `field:"optional" json:"lifecycle" yaml:"lifecycle"`
	// Experimental.
	Provider cdktf.TerraformProvider `field:"optional" json:"provider" yaml:"provider"`
	// Experimental.
	Provisioners *[]interface{} `field:"optional" json:"provisioners" yaml:"provisioners"`
	// Last, exclusive time from the range.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/chronicle_data_export#end_time ChronicleDataExport#end_time}
	EndTime *string `field:"required" json:"endTime" yaml:"endTime"`
	// Link to the destination Cloud Storage bucket.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/chronicle_data_export#gcs_bucket ChronicleDataExport#gcs_bucket}
	GcsBucket *string `field:"required" json:"gcsBucket" yaml:"gcsBucket"`
	// The unique identifier for the Chronicle instance.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/chronicle_data_export#instance ChronicleDataExport#instance}
	Instance *string `field:"required" json:"instance" yaml:"instance"`
	// The location of the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/chronicle_data_export#location ChronicleDataExport#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// Start, inclusive time from the range.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/chronicle_data_export#start_time ChronicleDataExport#start_time}
	StartTime *string `field:"required" json:"startTime" yaml:"startTime"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/chronicle_data_export#id ChronicleDataExport#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// The specific log types to include in the Data Export request.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/chronicle_data_export#include_log_types ChronicleDataExport#include_log_types}
	IncludeLogTypes *[]*string `field:"optional" json:"includeLogTypes" yaml:"includeLogTypes"`
	// ingestion_labels block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/chronicle_data_export#ingestion_labels ChronicleDataExport#ingestion_labels}
	IngestionLabels interface{} `field:"optional" json:"ingestionLabels" yaml:"ingestionLabels"`
	// The namespaces used to filter the export.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/chronicle_data_export#namespaces ChronicleDataExport#namespaces}
	Namespaces *[]*string `field:"optional" json:"namespaces" yaml:"namespaces"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/chronicle_data_export#project ChronicleDataExport#project}.
	Project *string `field:"optional" json:"project" yaml:"project"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/chronicle_data_export#timeouts ChronicleDataExport#timeouts}
	Timeouts *ChronicleDataExportTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

