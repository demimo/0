package repository

import (
	"database/sql"
	"errors"

	"backend/internal/platform"
)

func deleteMessages(tx *sql.Tx, query string, arg any) ([]int64, error) {
	return platform.Collect[int64](tx, "WITH removed AS ("+query+
		" RETURNING file_id) SELECT file_id FROM removed WHERE file_id IS NOT NULL", arg)
}

func (r *CompanyMessageRepo) DeleteByCompany(tx *sql.Tx, ids []int64) ([]int64, error) {
	return deleteMessages(tx, "DELETE FROM chats.company_messages WHERE company_id=ANY($1)", ids)
}

func (r *CompanyTaskMessageRepo) DeleteByTask(tx *sql.Tx, ids []int64) ([]int64, error) {
	return deleteMessages(tx, "DELETE FROM chats.company_task_messages WHERE task_id=ANY($1)", ids)
}

// Исторические переписки личных задач храним до удаления самой задачи.
func (r *CompanyTaskMessageRepo) DeletePersonal(tx *sql.Tx, ids []int64) ([]int64, error) {
	return deleteMessages(tx, "DELETE FROM chats.personal_task_messages WHERE task_id=ANY($1)", ids)
}

const abandonedDialog = `NOT EXISTS (SELECT 1 FROM users.profiles p WHERE p.id=m.author_id)
	AND NOT EXISTS (SELECT 1 FROM users.profiles p WHERE p.id=m.recipient_id)`

func (r *DirectMessageRepo) DeleteByProfile(tx *sql.Tx, id int64) ([]int64, error) {
	return deleteMessages(tx, `DELETE FROM chats.direct_messages m
		WHERE (m.author_id=$1 OR m.recipient_id=$1) AND `+abandonedDialog, id)
}

func (r *DirectMessageRepo) DeleteOrphans() error {
	_, err := r.db.Exec("DELETE FROM direct_messages m WHERE " + abandonedDialog)
	return err
}

func (r *CompanyMessageRepo) DeleteOrphans() error {
	_, err := r.db.Exec(`DELETE FROM company_messages m
		WHERE NOT EXISTS (SELECT 1 FROM companies.companies c WHERE c.id=m.company_id)`)
	return err
}

func (r *CompanyTaskMessageRepo) DeleteOrphans() error {
	_, companyErr := r.db.Exec(`DELETE FROM company_task_messages m
		WHERE NOT EXISTS (SELECT 1 FROM tasks.company_tasks t WHERE t.id=m.task_id)`)
	_, personalErr := r.db.Exec(`DELETE FROM personal_task_messages m
		WHERE NOT EXISTS (SELECT 1 FROM tasks.personal_tasks t WHERE t.id=m.task_id)`)
	return errors.Join(companyErr, personalErr)
}
