package repository

const (
	createTaskQuery = `INSERT INTO tasks (owner_id, title, description) VALUES ($1, $2, $3) RETURNING id`

	listTasksQuery        = `SELECT id, owner_id, title, description FROM tasks ORDER BY id`
	listTasksByOwnerQuery = `SELECT id, owner_id, title, description FROM tasks WHERE owner_id = $1 ORDER BY id`

	getTaskByIDQuery = `SELECT id, owner_id, title, description FROM tasks WHERE id = $1`

	deleteTaskQuery = `DELETE FROM tasks WHERE id = $1`

	updateTaskQuery = `
		UPDATE tasks
		SET title = COALESCE($2, title),
		    description = COALESCE($3, description)
		WHERE id = $1
		RETURNING id`
)
