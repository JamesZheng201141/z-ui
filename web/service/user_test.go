package service

import (
	"path/filepath"
	"testing"
	"z-ui/database"
)

func TestUserCredentialsCanBeUpdated(t *testing.T) {
	err := database.InitDB(filepath.Join(t.TempDir(), "z-ui.db"))
	if err != nil {
		t.Fatal(err)
	}

	userService := UserService{}
	if err = userService.UpdateFirstUser("cli-user", "cli-password"); err != nil {
		t.Fatalf("update first user: %v", err)
	}
	if userService.CheckUser("cli-user", "cli-password") == nil {
		t.Fatal("credentials updated from command line do not work")
	}

	if err = userService.UpdateUser(1, "panel-user", "panel-password"); err != nil {
		t.Fatalf("update panel user: %v", err)
	}
	if userService.CheckUser("panel-user", "panel-password") == nil {
		t.Fatal("credentials updated from panel do not work")
	}
	if userService.CheckUser("cli-user", "cli-password") != nil {
		t.Fatal("old credentials still work after update")
	}
}
