package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func TestTheTodoListShowsTodos(t *testing.T) {
	client := tests.New(t)
	todo := client.Create(factories.Todo)

	client.Get("/todos").
		AssertOK().
		AssertInertia("Todos/Index").
		AssertProp("todos.0.title", todo.Title).
		AssertProp("todos.0.completed", false)
}

func TestTodosCanBeCreated(t *testing.T) {
	client := tests.New(t)

	client.Post("/todos", url.Values{"title": {"牛乳を買う"}}).
		AssertRedirect("/todos")

	client.AssertDatabaseHas("todos", db.Values{"title": "牛乳を買う", "completed": false})
}

func TestTodosRequireATitle(t *testing.T) {
	client := tests.New(t)

	client.Post("/todos", url.Values{"title": {""}}).
		AssertInvalid("title")

	client.AssertDatabaseCount("todos", 0)
}

func TestTodosCanBeCompleted(t *testing.T) {
	client := tests.New(t)
	todo := client.Create(factories.Todo)

	client.PatchJSON(fmt.Sprintf("/todos/%d", todo.ID), map[string]any{"completed": true}).
		AssertRedirect("/todos")

	client.AssertDatabaseHas("todos", db.Values{"id": todo.ID, "title": todo.Title, "completed": true})
}

func TestTodosCanBeRenamed(t *testing.T) {
	client := tests.New(t)
	todo := client.Create(factories.Todo.State(factories.Completed))

	client.PatchJSON(fmt.Sprintf("/todos/%d", todo.ID), map[string]any{"title": "新しいタイトル"}).
		AssertRedirect("/todos")

	client.AssertDatabaseHas("todos", db.Values{"id": todo.ID, "title": "新しいタイトル", "completed": true})
}

func TestTodosCanBeDeleted(t *testing.T) {
	client := tests.New(t)
	todo := client.Create(factories.Todo)

	client.Delete(fmt.Sprintf("/todos/%d", todo.ID)).
		AssertRedirect("/todos")

	client.AssertDatabaseMissing("todos", db.Values{"id": todo.ID})
}

func TestUpdatingAMissingTodoReturnsNotFound(t *testing.T) {
	client := tests.New(t)

	client.PatchJSON("/todos/999999", map[string]any{"completed": true}).
		AssertNotFound()
}
