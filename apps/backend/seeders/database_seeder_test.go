package seeders

import (
	"mini-erp/backend/internal/modules/identity"
	"mini-erp/backend/internal/platform/database"
	"mini-erp/backend/internal/testutil"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestSeedIsRepeatableWithoutReset(t *testing.T) {
	db := testutil.Database(t)
	if err := database.Migrate(db); err != nil {
		t.Fatal(err)
	}
	if err := Run(db, ""); err != nil {
		t.Fatal(err)
	}
	var user identity.User
	if err := db.Where("username = ?", InitialAdminUsername).First(&user).Error; err != nil {
		t.Fatal(err)
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(InitialAdminPassword)) != nil {
		t.Fatal("initial credential mismatch")
	}
	changed, _ := bcrypt.GenerateFromPassword([]byte("ChangedPassword123!"), bcrypt.DefaultCost)
	db.Model(&user).Update("password_hash", string(changed))
	db.Where("user_id = ?", user.ID).Delete(&identity.UserRole{})
	var role identity.Role
	db.Where("name = ?", "gudang").First(&role)
	db.Where("role_id = ?", role.ID).Delete(&identity.RolePermission{})
	if err := Run(db, ""); err != nil {
		t.Fatal(err)
	}
	db.First(&user, user.ID)
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte("ChangedPassword123!")) != nil {
		t.Fatal("seeder reset password")
	}
	var n int64
	db.Model(&identity.UserRole{}).Where("user_id = ?", user.ID).Count(&n)
	if n != 0 {
		t.Fatal("seeder restored revoked role")
	}
	db.Model(&identity.RolePermission{}).Where("role_id = ?", role.ID).Count(&n)
	if n != 0 {
		t.Fatal("seeder reset customized role")
	}
	if err := Run(db, "PermissionSeeder"); err != nil {
		t.Fatal(err)
	}
	if err := Run(db, "UnknownSeeder"); err == nil {
		t.Fatal("unknown seeder accepted")
	}
	db.Model(&identity.User{}).Where("username = ?", InitialAdminUsername).Count(&n)
	if n != 1 {
		t.Fatal("duplicate admin")
	}
}
