package migrationcenterassetsexportjob


type MigrationCenterAssetsExportJobSignedUriDestination struct {
	// The file format to export. Possible values: CSV XLSX.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/migration_center_assets_export_job#file_format MigrationCenterAssetsExportJob#file_format}
	FileFormat *string `field:"required" json:"fileFormat" yaml:"fileFormat"`
}

