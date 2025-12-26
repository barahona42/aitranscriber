package jobs

import _ "embed"

var (
	//go:embed resources/create_jobs_table.sqlite
	filedb_query_create_jobs_table string
	//go:embed resources/insert_job.sqlite
	filedb_query_insert_job string
	//go:embed resources/close_job.sqlite
	filedb_query_close_job string
	//go:embed resources/get_job_status.sqlite
	filedb_query_get_job_status string
	//go:embed resources/create_jobfiles_table.sqlite
	filedb_query_create_jobfiles_table string
	//go:embed resources/store_job_file.sqlite
	filedb_query_store_job_file string
	//go:embed resources/get_job_file.sqlite
	filedb_query_get_job_file string
)
