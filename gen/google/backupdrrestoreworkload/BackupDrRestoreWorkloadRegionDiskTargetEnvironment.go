package backupdrrestoreworkload


type BackupDrRestoreWorkloadRegionDiskTargetEnvironment struct {
	// Required. Target project for the disk.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/backup_dr_restore_workload#project BackupDrRestoreWorkload#project}
	Project *string `field:"required" json:"project" yaml:"project"`
	// Required. Target region for the disk.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/backup_dr_restore_workload#region BackupDrRestoreWorkload#region}
	Region *string `field:"required" json:"region" yaml:"region"`
	// Required. Target URLs of the replica zones for the disk.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/backup_dr_restore_workload#replica_zones BackupDrRestoreWorkload#replica_zones}
	ReplicaZones *[]*string `field:"required" json:"replicaZones" yaml:"replicaZones"`
	// If true, use the BackupDR P4SA credentials for same-project restores. Default is false.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/backup_dr_restore_workload#use_project_service_account BackupDrRestoreWorkload#use_project_service_account}
	UseProjectServiceAccount interface{} `field:"optional" json:"useProjectServiceAccount" yaml:"useProjectServiceAccount"`
}

