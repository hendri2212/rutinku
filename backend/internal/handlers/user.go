package handlers

import (
	"default/internal/models"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var errChildPinInUse = errors.New("PIN sudah digunakan oleh anak lain di keluarga ini")

type UserHandler struct {
	db *gorm.DB
}

func UsersHandler(db *gorm.DB) *UserHandler {
	return &UserHandler{db: db}
}

func (h *UserHandler) GetUsers(c *gin.Context) {
	// ambil role dari context (set di middleware)
	roleIfc, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing role in context"})
		return
	}
	userRole := roleIfc.(string)

	var users []models.User
	dbQuery := h.db.Model(&models.User{}).Select(
		"id",
		"family_id",
		"role",
		"display_name",
		"avatar_url",
		"login_type",
		"email",
		"phone",
		"status",
		"created_at",
		"updated_at",
	)
	requestedRole := strings.TrimSpace(c.Query("role"))

	switch userRole {
	case string(models.UserRoleParent):
		userID := c.GetUint("user_id")
		var parent models.User
		if err := h.db.Select("family_id", "role").First(&parent, userID).Error; err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid user"})
			return
		}
		if parent.Role != models.UserRoleParent {
			c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}
		dbQuery = dbQuery.Where("family_id = ?", parent.FamilyID)
	default:
		// child: hanya boleh lihat diri sendiri
		userID := c.GetUint("user_id")
		dbQuery = dbQuery.Where("id = ?", userID)
	}

	if requestedRole != "" {
		dbQuery = dbQuery.Where("role = ?", requestedRole)
	}

	if err := dbQuery.Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, users)
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	type CreateUserInput struct {
		FamilyID    uint64               `json:"family_id" binding:"required"`
		Role        models.UserRole      `json:"role" binding:"required"`
		DisplayName string               `json:"display_name" binding:"required"`
		AvatarURL   *string              `json:"avatar_url"`
		LoginType   models.UserLoginType `json:"login_type" binding:"required"`
		Email       *string              `json:"email"`
		Phone       *string              `json:"phone"`
		Pin         *string              `json:"pin"`
		Status      *models.UserStatus   `json:"status"`
	}

	var input CreateUserInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user := models.User{
		FamilyID:    input.FamilyID,
		Role:        input.Role,
		DisplayName: input.DisplayName,
		AvatarURL:   input.AvatarURL,
		LoginType:   input.LoginType,
		Email:       input.Email,
		Phone:       input.Phone,
		Status:      models.UserStatusActive,
	}

	if input.Status != nil {
		user.Status = *input.Status
	}

	if input.Pin != nil && *input.Pin != "" {
		hashedPin, err := bcrypt.GenerateFromPassword([]byte(*input.Pin), bcrypt.DefaultCost)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash pin"})
			return
		}
		user.PinHash = ptrString(string(hashedPin))
	}

	if err := h.db.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"id":    user.ID,
		"email": user.Email,
	})
}

func (h *UserHandler) CreateChild(c *gin.Context) {
	type CreateChildInput struct {
		DisplayName string             `json:"display_name" binding:"required"`
		Nickname    *string            `json:"nickname"`
		AvatarURL   *string            `json:"avatar_url"`
		Pin         string             `json:"pin" binding:"required"`
		Status      *models.UserStatus `json:"status"`
	}

	roleIfc, exists := c.Get("user_role")
	if !exists || roleIfc.(string) != string(models.UserRoleParent) {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}

	var input CreateChildInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	pin := strings.TrimSpace(input.Pin)
	if len(pin) < 4 || len(pin) > 6 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "PIN harus 4-6 digit"})
		return
	}

	displayName := strings.TrimSpace(input.DisplayName)
	if input.Nickname != nil && strings.TrimSpace(*input.Nickname) != "" {
		displayName = strings.TrimSpace(*input.Nickname)
	}
	if displayName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "display_name wajib diisi"})
		return
	}

	userID := c.GetUint("user_id")
	var parent models.User
	if err := h.db.First(&parent, userID).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid user"})
		return
	}
	if parent.Role != models.UserRoleParent {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}

	hashedPin, err := bcrypt.GenerateFromPassword([]byte(pin), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash pin"})
		return
	}

	user := models.User{
		FamilyID:    parent.FamilyID,
		Role:        models.UserRoleChild,
		DisplayName: displayName,
		AvatarURL:   input.AvatarURL,
		LoginType:   models.UserLoginTypePin,
		PinHash:     ptrString(string(hashedPin)),
		Status:      models.UserStatusActive,
	}
	if input.Status != nil {
		user.Status = *input.Status
	}

	err = h.db.Transaction(func(tx *gorm.DB) error {
		if err := checkChildPinAvailability(tx, parent.FamilyID, 0, pin); err != nil {
			return err
		}
		return tx.Create(&user).Error
	})
	if errors.Is(err, errChildPinInUse) {
		c.JSON(http.StatusConflict, gin.H{"error": errChildPinInUse.Error()})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menambahkan akun anak"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"id":           user.ID,
		"display_name": user.DisplayName,
		"role":         user.Role,
		"status":       user.Status,
	})
}

func (h *UserHandler) UpdateChildPin(c *gin.Context) {
	if c.GetString("user_role") != string(models.UserRoleParent) {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}

	childID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || childID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID anak tidak valid"})
		return
	}

	var input struct {
		Pin string `json:"pin" binding:"required,min=4,max=6"`
	}
	if err := c.ShouldBindJSON(&input); err != nil || strings.Trim(input.Pin, "0123456789") != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "PIN harus 4-6 digit"})
		return
	}

	var parent models.User
	if err := h.db.Select("family_id", "role", "status").First(&parent, c.GetUint("user_id")).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid user"})
		return
	}
	if parent.Role != models.UserRoleParent || parent.Status != models.UserStatusActive {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}

	hashedPin, err := bcrypt.GenerateFromPassword([]byte(input.Pin), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengubah PIN anak"})
		return
	}

	err = h.db.Transaction(func(tx *gorm.DB) error {
		child := tx.Model(&models.User{}).
			Where("id = ? AND family_id = ? AND role = ?", childID, parent.FamilyID, models.UserRoleChild)
		var target models.User
		if err := child.Session(&gorm.Session{}).Select("id").Take(&target).Error; err != nil {
			return err
		}
		if err := checkChildPinAvailability(tx, parent.FamilyID, childID, input.Pin); err != nil {
			return err
		}
		result := child.Update("pin_hash", string(hashedPin))
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "Akun anak tidak ditemukan"})
	case errors.Is(err, errChildPinInUse):
		c.JSON(http.StatusConflict, gin.H{"error": errChildPinInUse.Error()})
	case err != nil:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengubah PIN anak"})
	default:
		c.Status(http.StatusNoContent)
	}
}

// Login anak memakai email keluarga dan PIN, sehingga PIN harus unik dalam satu keluarga.
func checkChildPinAvailability(tx *gorm.DB, familyID, childID uint64, pin string) error {
	var family models.Family
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").First(&family, familyID).Error; err != nil {
		return err
	}

	var siblings []models.User
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("pin_hash").
		Where("family_id = ? AND role = ? AND id <> ? AND pin_hash IS NOT NULL", familyID, models.UserRoleChild, childID).
		Find(&siblings).Error; err != nil {
		return err
	}
	for _, sibling := range siblings {
		if bcrypt.CompareHashAndPassword([]byte(*sibling.PinHash), []byte(pin)) == nil {
			return errChildPinInUse
		}
	}
	return nil
}

func (h *UserHandler) GetChildren(c *gin.Context) {
	roleIfc, exists := c.Get("user_role")
	if !exists || roleIfc.(string) != string(models.UserRoleParent) {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}

	userID := c.GetUint("user_id")
	var parent models.User
	if err := h.db.Select("family_id", "role").First(&parent, userID).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid user"})
		return
	}
	if parent.Role != models.UserRoleParent {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}

	var children []models.User
	if err := h.db.Model(&models.User{}).
		Select(
			"id",
			"family_id",
			"role",
			"display_name",
			"avatar_url",
			"login_type",
			"email",
			"phone",
			"status",
			"created_at",
			"updated_at",
		).
		Where("family_id = ? AND role = ?", parent.FamilyID, models.UserRoleChild).
		Find(&children).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, children)
}

func (h *UserHandler) GetFamily(c *gin.Context) {
	roleIfc, exists := c.Get("user_role")
	if !exists || roleIfc.(string) != string(models.UserRoleParent) {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}

	userID := c.GetUint("user_id")
	var parent models.User
	if err := h.db.Select("family_id", "role").First(&parent, userID).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid user"})
		return
	}
	if parent.Role != models.UserRoleParent {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}

	var family models.Family
	if err := h.db.First(&family, parent.FamilyID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "family not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load family"})
		return
	}

	c.JSON(http.StatusOK, family)
}

func (h *UserHandler) UpdateFamily(c *gin.Context) {
	type UpdateFamilyInput struct {
		Name     string `json:"name" binding:"required"`
		Timezone string `json:"timezone" binding:"required"`
	}

	roleIfc, exists := c.Get("user_role")
	if !exists || roleIfc.(string) != string(models.UserRoleParent) {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}

	userID := c.GetUint("user_id")
	var parent models.User
	if err := h.db.Select("family_id", "role").First(&parent, userID).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid user"})
		return
	}
	if parent.Role != models.UserRoleParent {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}

	var input UpdateFamilyInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	name := strings.TrimSpace(input.Name)
	timezone := strings.TrimSpace(input.Timezone)
	if name == "" || timezone == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "nama keluarga dan timezone wajib diisi"})
		return
	}
	if _, err := time.LoadLocation(timezone); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "timezone tidak valid"})
		return
	}

	var family models.Family
	if err := h.db.First(&family, parent.FamilyID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "family not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load family"})
		return
	}

	family.Name = name
	family.Timezone = timezone
	if err := h.db.Save(&family).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update family"})
		return
	}

	c.JSON(http.StatusOK, family)
}

// Hanya user itu sendiri yang bisa lihat datanya
// func (h *UserHandler) GetUserByID(c *gin.Context) {
// 	idParam := c.Param("id")
// 	requestedID, err := strconv.ParseUint(idParam, 10, 64)
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
// 		return
// 	}

//		loggedInUserID := c.GetUint("user_id")
//		if uint(requestedID) != loggedInUserID {
//			c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
//			return
//		}
//		var user models.User
//		if err := h.db.Preload("Position").Preload("Leader").First(&user, requestedID).Error; err != nil {
//			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
//			return
//		}
//		c.JSON(http.StatusOK, user)
//	}
func (h *UserHandler) GetUserByID(c *gin.Context) {
	id := c.Param("id")
	var user models.User
	if err := h.db.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	c.JSON(http.StatusOK, user)
}

func (h *UserHandler) UpdateUser(c *gin.Context) {
	id := c.Param("id")
	var user models.User
	if err := h.db.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	form, err := c.MultipartForm()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid multipart form"})
		return
	}

	// Update data dari form field
	if displayName := form.Value["display_name"]; len(displayName) > 0 {
		user.DisplayName = displayName[0]
	}
	if email := form.Value["email"]; len(email) > 0 {
		user.Email = &email[0]
	}
	if phone := form.Value["phone"]; len(phone) > 0 {
		user.Phone = &phone[0]
	}

	if avatarURL := form.Value["avatar_url"]; len(avatarURL) > 0 {
		user.AvatarURL = &avatarURL[0]
	}

	if role := form.Value["role"]; len(role) > 0 {
		user.Role = models.UserRole(role[0])
	}

	if loginType := form.Value["login_type"]; len(loginType) > 0 {
		user.LoginType = models.UserLoginType(loginType[0])
	}

	if status := form.Value["status"]; len(status) > 0 {
		user.Status = models.UserStatus(status[0])
	}

	if familyID := form.Value["family_id"]; len(familyID) > 0 && familyID[0] != "" {
		if idVal, err := strconv.ParseUint(familyID[0], 10, 64); err == nil {
			user.FamilyID = idVal
		}
	}

	if pin := form.Value["pin"]; len(pin) > 0 && pin[0] != "" {
		hashedPin, err := bcrypt.GenerateFromPassword([]byte(pin[0]), bcrypt.DefaultCost)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash pin"})
			return
		}
		user.PinHash = ptrString(string(hashedPin))
	}

	if err := h.db.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, user)
}

func (h *UserHandler) DeleteUser(c *gin.Context) {
	id := c.Param("id")
	var user models.User
	if err := h.db.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	h.db.Delete(&user)

	c.JSON(http.StatusOK, gin.H{"message": "user deleted"})
}

func (h *UserHandler) RegisterFamily(c *gin.Context) {
	var errParentEmailExists = errors.New("parent email already exists")

	type RegisterFamilyInput struct {
		FamilyName string `json:"family_name" binding:"required"`
		ParentName string `json:"parent_name" binding:"required"`
		Email      string `json:"email" binding:"required,email"`
		Pin        string `json:"pin" binding:"required"`
		Timezone   string `json:"timezone"`
	}

	var input RegisterFamilyInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	familyName := strings.TrimSpace(input.FamilyName)
	parentName := strings.TrimSpace(input.ParentName)
	email := strings.ToLower(strings.TrimSpace(input.Email))
	pin := strings.TrimSpace(input.Pin)
	timezone := strings.TrimSpace(input.Timezone)

	if familyName == "" || parentName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "nama keluarga dan nama orang tua wajib diisi"})
		return
	}
	if len(pin) < 4 || len(pin) > 6 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "PIN harus 4-6 digit"})
		return
	}
	if timezone == "" {
		timezone = "Asia/Jakarta"
	}

	hashedPin, err := bcrypt.GenerateFromPassword([]byte(pin), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash pin"})
		return
	}

	var createdFamily models.Family
	var createdParent models.User
	err = h.db.Transaction(func(tx *gorm.DB) error {
		var existingParent models.User
		if err := tx.Where("email = ? AND role = ?", email, models.UserRoleParent).First(&existingParent).Error; err == nil {
			return errParentEmailExists
		} else if err != nil && err != gorm.ErrRecordNotFound {
			return err
		}

		createdFamily = models.Family{
			Name:     familyName,
			Timezone: timezone,
		}
		if err := tx.Create(&createdFamily).Error; err != nil {
			return err
		}

		createdParent = models.User{
			FamilyID:    createdFamily.ID,
			Role:        models.UserRoleParent,
			DisplayName: parentName,
			LoginType:   models.UserLoginTypeEmail,
			Email:       ptrString(email),
			PinHash:     ptrString(string(hashedPin)),
			Status:      models.UserStatusActive,
		}
		if err := tx.Create(&createdParent).Error; err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		if errors.Is(err, errParentEmailExists) {
			c.JSON(http.StatusConflict, gin.H{"error": "email orang tua sudah terdaftar"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create family"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"family_id": createdFamily.ID,
		"user_id":   createdParent.ID,
	})
}

var jwtKey = []byte("secret_key") // Ganti dengan lebih aman untuk production

type LoginInput struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (h *UserHandler) LoginParent(c *gin.Context) {
	var input LoginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var user models.User
	if err := h.db.
		Where("email = ? AND role = ?", input.Email, models.UserRoleParent).
		First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
		log.Printf("login failed portal=parent email=%s reason=parent_not_found", input.Email)
		return
	}
	if user.Status != models.UserStatusActive {
		c.JSON(http.StatusForbidden, gin.H{"error": "akun tidak aktif"})
		log.Printf("login failed portal=parent email=%s reason=inactive", input.Email)
		return
	}
	if user.PinHash == nil || bcrypt.CompareHashAndPassword([]byte(*user.PinHash), []byte(input.Password)) != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
		log.Printf("login failed portal=parent email=%s reason=pin_mismatch", input.Email)
		return
	}

	h.respondLogin(c, user, "parent", input.Email)
}

func (h *UserHandler) LoginChild(c *gin.Context) {
	var input LoginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var parent models.User
	if err := h.db.
		Where("email = ? AND role = ?", input.Email, models.UserRoleParent).
		First(&parent).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
		log.Printf("login failed portal=child email=%s reason=parent_not_found", input.Email)
		return
	}
	if parent.Status != models.UserStatusActive {
		c.JSON(http.StatusForbidden, gin.H{"error": "akun keluarga tidak aktif"})
		log.Printf("login failed portal=child email=%s reason=parent_inactive", input.Email)
		return
	}

	var children []models.User
	if err := h.db.
		Where("family_id = ? AND role = ?", parent.FamilyID, models.UserRoleChild).
		Where("status = ?", models.UserStatusActive).
		Find(&children).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not process login"})
		log.Printf("login failed portal=child email=%s reason=children_query_error err=%v", input.Email, err)
		return
	}

	for _, child := range children {
		if child.PinHash == nil {
			continue
		}
		if bcrypt.CompareHashAndPassword([]byte(*child.PinHash), []byte(input.Password)) == nil {
			h.respondLogin(c, child, "child", input.Email)
			return
		}
	}

	c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
	log.Printf("login failed portal=child email=%s reason=pin_mismatch", input.Email)
}

func (h *UserHandler) respondLogin(c *gin.Context, user models.User, portal, email string) {
	log.Printf("login success portal=%s email=%s user_id=%d role=%s", portal, email, user.ID, user.Role)
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"role":    string(user.Role),
		"exp":     time.Now().Add(time.Hour * 24).Unix(),
	})

	tokenString, err := token.SignedString(jwtKey)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": tokenString})
}

func (h *UserHandler) Me(c *gin.Context) {
	claims := c.MustGet("claims").(jwt.MapClaims)
	userID := uint(claims["user_id"].(float64))

	var user models.User
	if err := h.db.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":           user.ID,
		"display_name": user.DisplayName,
		"avatar_url":   user.AvatarURL,
		"role":         user.Role,
	})
}

func ptrString(v string) *string {
	return &v
}
