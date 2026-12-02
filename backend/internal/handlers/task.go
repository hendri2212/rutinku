package handlers

import (
	"default/internal/models"
	"errors"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type TaskHandler struct {
	db *gorm.DB
}

func TasksHandler(db *gorm.DB) *TaskHandler {
	return &TaskHandler{db: db}
}

type createTaskScheduleInput struct {
	ScheduleType models.TaskScheduleType `json:"schedule_type" binding:"required"`
	RRule        *string                 `json:"rrule"`
	StartDate    *time.Time              `json:"start_date"`
	EndDate      *time.Time              `json:"end_date"`
}

type createTaskAttachmentInput struct {
	Kind       models.TaskAttachmentKind `json:"kind"`
	StorageKey string                    `json:"storage_key"`
	PublicURL  *string                   `json:"public_url"`
	MimeType   *string                   `json:"mime_type"`
	SizeBytes  *int64                    `json:"size_bytes"`
	Width      *int                      `json:"width"`
	Height     *int                      `json:"height"`
}

type createTaskInput struct {
	Type                  models.TaskType             `json:"type" binding:"required"`
	Title                 string                      `json:"title" binding:"required"`
	Description           *string                     `json:"description"`
	AssignedChildID       *uint64                     `json:"assigned_child_id"`
	RequiresApproval      *bool                       `json:"requires_approval"`
	AllowChildUploadProof *bool                       `json:"allow_child_upload_proof"`
	MaxProofPhotos        *uint8                      `json:"max_proof_photos"`
	DueAt                 *time.Time                  `json:"due_at"`
	DueAtLocal            *string                     `json:"due_at_local"`
	Priority              *int8                       `json:"priority"`
	Status                *models.TaskStatus          `json:"status"`
	RewardMode            *models.TaskRewardMode      `json:"reward_mode"`
	EarnPoints            *int                        `json:"earn_points"`
	DirectRewardID        *uint64                     `json:"direct_reward_id"`
	DirectRewardQty       *int                        `json:"direct_reward_qty"`
	Attachments           []createTaskAttachmentInput `json:"attachments"`
	Schedule              *createTaskScheduleInput    `json:"schedule"`
}

func (h *TaskHandler) CreateTask(c *gin.Context) {
	roleIfc, exists := c.Get("user_role")
	if !exists || roleIfc.(string) != string(models.UserRoleParent) {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}

	var input createTaskInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetUint("user_id")
	var parent models.User
	if err := h.db.Select("id", "family_id", "role").First(&parent, userID).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid user"})
		return
	}
	if parent.Role != models.UserRoleParent {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}

	if err := h.validateAssignedChild(parent.FamilyID, input.Type, input.AssignedChildID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	_, familyLocation, err := h.loadFamilyLocation(parent.FamilyID)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, gorm.ErrRecordNotFound) {
			status = http.StatusBadRequest
		}
		c.JSON(status, gin.H{"error": "invalid family timezone"})
		return
	}

	normalizedDueAt, err := normalizeDueAtInput(input.DueAt, input.DueAtLocal, familyLocation)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	rewardMode := models.TaskRewardModeNone
	if input.RewardMode != nil {
		rewardMode = *input.RewardMode
	}
	earnPoints := 0
	if input.EarnPoints != nil {
		earnPoints = *input.EarnPoints
	}
	directRewardQty := 1
	if input.DirectRewardQty != nil {
		directRewardQty = *input.DirectRewardQty
	}
	rewardRule := models.TaskRewardRule{
		RewardMode:      rewardMode,
		EarnPoints:      earnPoints,
		DirectRewardID:  input.DirectRewardID,
		DirectRewardQty: directRewardQty,
	}
	if err := h.validateTaskRewardInput(parent.FamilyID, &rewardRule); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	attachments := make([]models.TaskAttachment, 0, len(input.Attachments))
	for i, item := range input.Attachments {
		if strings.TrimSpace(item.StorageKey) == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "attachments[" + strconv.Itoa(i) + "].storage_key is required"})
			return
		}
		attachments = append(attachments, models.TaskAttachment{
			UploaderUserID: uint64(parent.ID),
			Kind:           item.Kind,
			StorageKey:     strings.TrimSpace(item.StorageKey),
			PublicURL:      item.PublicURL,
			MimeType:       item.MimeType,
			SizeBytes:      item.SizeBytes,
			Width:          item.Width,
			Height:         item.Height,
		})
	}

	task := models.Task{
		FamilyID:              parent.FamilyID,
		Type:                  input.Type,
		Title:                 strings.TrimSpace(input.Title),
		Description:           input.Description,
		CreatedByID:           uint64(parent.ID),
		AssignedChildID:       input.AssignedChildID,
		RequiresApproval:      true,
		HasReward:             rewardMode != models.TaskRewardModeNone,
		AllowChildUploadProof: true,
		MaxProofPhotos:        3,
		DueAt:                 normalizedDueAt,
		Priority:              0,
		Status:                models.TaskStatusActive,
	}

	if input.RequiresApproval != nil {
		task.RequiresApproval = *input.RequiresApproval
	}
	if input.AllowChildUploadProof != nil {
		task.AllowChildUploadProof = *input.AllowChildUploadProof
	}
	if input.MaxProofPhotos != nil {
		task.MaxProofPhotos = *input.MaxProofPhotos
	}
	if input.Priority != nil {
		task.Priority = *input.Priority
	}
	if input.Status != nil {
		task.Status = *input.Status
	}

	var schedule *models.TaskSchedule
	if input.Schedule != nil {
		schedule = &models.TaskSchedule{
			ScheduleType: input.Schedule.ScheduleType,
			RRule:        input.Schedule.RRule,
			StartDate:    input.Schedule.StartDate,
			EndDate:      input.Schedule.EndDate,
		}
	}

	if err := h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Select(
			"FamilyID",
			"Type",
			"Title",
			"Description",
			"CreatedByID",
			"AssignedChildID",
			"RequiresApproval",
			"HasReward",
			"AllowChildUploadProof",
			"MaxProofPhotos",
			"DueAt",
			"Priority",
			"Status",
		).Create(&task).Error; err != nil {
			return err
		}

		if schedule != nil {
			schedule.TaskID = task.ID
			if err := tx.Create(schedule).Error; err != nil {
				return err
			}
			task.Schedules = []models.TaskSchedule{*schedule}
		}

		rewardRule.TaskID = task.ID
		if err := tx.Create(&rewardRule).Error; err != nil {
			return err
		}
		task.RewardRule = &rewardRule

		if len(attachments) > 0 {
			for i := range attachments {
				attachments[i].TaskID = task.ID
			}
			if err := tx.Create(&attachments).Error; err != nil {
				return err
			}
			task.Attachments = attachments
		}

		return nil
	}); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, task)
}

func (h *TaskHandler) GetRewardCatalog(c *gin.Context) {
	userID := c.GetUint("user_id")
	var user models.User
	if err := h.db.Select("id", "family_id").First(&user, userID).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid user"})
		return
	}

	activeOnly := c.DefaultQuery("active", "1") != "0"
	query := h.db.Where("family_id = ?", user.FamilyID)
	if activeOnly {
		query = query.Where("is_active = ?", true)
	}

	var rewards []models.RewardCatalog
	if err := query.Order("name ASC").Find(&rewards).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, rewards)
}

type todayTaskItem struct {
	ID             uint64  `json:"id"`
	TaskID         uint64  `json:"task_id"`
	TaskInstanceID *uint64 `json:"task_instance_id,omitempty"`
	Title          string  `json:"title"`
	Type           string  `json:"type"`
	ScheduledAt    string  `json:"scheduled_at"`
	TimeLabel      string  `json:"time_label"`
	Status         string  `json:"status"`
	StatusLabel    string  `json:"status_label"`
}

type calendarTaskItem struct {
	ID             uint64  `json:"id"`
	TaskID         uint64  `json:"task_id"`
	TaskInstanceID *uint64 `json:"task_instance_id,omitempty"`
	Title          string  `json:"title"`
	Type           string  `json:"type"`
	ScheduledAt    string  `json:"scheduled_at"`
	Day            int     `json:"day"`
	TimeLabel      string  `json:"time_label"`
	Status         string  `json:"status"`
	StatusLabel    string  `json:"status_label"`
}

type childHomeTaskItem struct {
	ID             uint64  `json:"id"`
	TaskID         uint64  `json:"task_id"`
	TaskInstanceID *uint64 `json:"task_instance_id,omitempty"`
	Title          string  `json:"title"`
	Type           string  `json:"type"`
	ScheduledAt    string  `json:"scheduled_at"`
	TimeLabel      string  `json:"time_label"`
	Status         string  `json:"status"`
	StatusLabel    string  `json:"status_label"`
}

type childTaskDetailResponse struct {
	ID               uint64  `json:"id"`
	TaskID           uint64  `json:"task_id"`
	TaskInstanceID   *uint64 `json:"task_instance_id,omitempty"`
	Title            string  `json:"title"`
	Type             string  `json:"type"`
	ScheduledAt      string  `json:"scheduled_at"`
	TimeLabel        string  `json:"time_label"`
	Status           string  `json:"status"`
	StatusLabel      string  `json:"status_label"`
	Description      *string `json:"description"`
	Priority         int8    `json:"priority"`
	RequiresApproval bool    `json:"requires_approval"`
}

func (h *TaskHandler) GetTodayTasks(c *gin.Context) {
	roleIfc, exists := c.Get("user_role")
	if !exists || roleIfc.(string) != string(models.UserRoleParent) {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}

	family, location, err := h.loadParentAndFamily(c.GetUint("user_id"))
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, gorm.ErrRecordNotFound) {
			status = http.StatusUnauthorized
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	nowInFamilyTZ := time.Now().In(location)
	startOfDay := time.Date(nowInFamilyTZ.Year(), nowInFamilyTZ.Month(), nowInFamilyTZ.Day(), 0, 0, 0, 0, location)
	endOfDay := startOfDay.Add(24 * time.Hour)
	startOfDayUTC := startOfDay.UTC()
	endOfDayUTC := endOfDay.UTC()

	var instances []models.TaskInstance
	if err := h.db.
		Preload("Task").
		Where("family_id = ? AND scheduled_for >= ? AND scheduled_for < ?", family.ID, startOfDayUTC, endOfDayUTC).
		Order("scheduled_for ASC").
		Find(&instances).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	items := make([]todayTaskItem, 0, len(instances))
	instanceTaskIDs := make(map[uint64]struct{}, len(instances))
	for _, instance := range instances {
		if instance.Task == nil {
			continue
		}
		instanceTaskIDs[instance.TaskID] = struct{}{}
		instanceID := instance.ID
		items = append(items, todayTaskItem{
			ID:             instance.ID,
			TaskID:         instance.TaskID,
			TaskInstanceID: &instanceID,
			Title:          instance.Task.Title,
			Type:           string(instance.Task.Type),
			ScheduledAt:    instance.ScheduledFor.In(location).Format(time.RFC3339),
			TimeLabel:      instance.ScheduledFor.In(location).Format("15:04"),
			Status:         string(instance.State),
			StatusLabel:    mapTaskInstanceStateLabel(instance.State),
		})
	}

	var tasks []models.Task
	if err := h.db.
		Where("family_id = ? AND status = ? AND due_at IS NOT NULL AND due_at >= ? AND due_at < ?", family.ID, models.TaskStatusActive, startOfDayUTC, endOfDayUTC).
		Order("due_at ASC").
		Find(&tasks).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	for _, task := range tasks {
		if _, exists := instanceTaskIDs[task.ID]; exists {
			continue
		}
		if task.DueAt == nil {
			continue
		}
		items = append(items, todayTaskItem{
			ID:          task.ID,
			TaskID:      task.ID,
			Title:       task.Title,
			Type:        string(task.Type),
			ScheduledAt: task.DueAt.In(location).Format(time.RFC3339),
			TimeLabel:   task.DueAt.In(location).Format("15:04"),
			Status:      string(task.Status),
			StatusLabel: mapTaskStatusLabel(task.Status),
		})
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].ScheduledAt < items[j].ScheduledAt
	})

	c.JSON(http.StatusOK, gin.H{
		"date":  startOfDay.Format("2006-01-02"),
		"items": items,
	})
}

func (h *TaskHandler) GetCalendarTasks(c *gin.Context) {
	roleIfc, exists := c.Get("user_role")
	if !exists || roleIfc.(string) != string(models.UserRoleParent) {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}

	family, location, err := h.loadParentAndFamily(c.GetUint("user_id"))
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, gorm.ErrRecordNotFound) {
			status = http.StatusUnauthorized
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	nowInFamilyTZ := time.Now().In(location)
	monthStart := time.Date(nowInFamilyTZ.Year(), nowInFamilyTZ.Month(), 1, 0, 0, 0, 0, location)
	monthParam := strings.TrimSpace(c.Query("month"))
	if monthParam != "" {
		parsedMonth, parseErr := time.ParseInLocation("2006-01", monthParam, location)
		if parseErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "month must use YYYY-MM format"})
			return
		}
		monthStart = time.Date(parsedMonth.Year(), parsedMonth.Month(), 1, 0, 0, 0, 0, location)
	}

	nextMonthStart := monthStart.AddDate(0, 1, 0)
	daysInMonth := nextMonthStart.AddDate(0, 0, -1).Day()
	leadingBlanks := (int(monthStart.Weekday()) + 6) % 7

	items, err := h.buildCalendarItems(family.ID, location, monthStart, nextMonthStart)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	startOfToday := time.Date(nowInFamilyTZ.Year(), nowInFamilyTZ.Month(), nowInFamilyTZ.Day(), 0, 0, 0, 0, location)
	todayDate := startOfToday.Format("2006-01-02")
	todayItems := make([]calendarTaskItem, 0)
	completedToday := 0
	for _, item := range items {
		if strings.HasPrefix(item.ScheduledAt, todayDate) {
			todayItems = append(todayItems, item)
			if item.Status == string(models.TaskInstanceStateDone) {
				completedToday++
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"month":          monthStart.Format("2006-01"),
		"month_label":    monthStart.Format("January 2006"),
		"leading_blanks": leadingBlanks,
		"days_in_month":  daysInMonth,
		"today_date":     todayDate,
		"items":          items,
		"today_items":    todayItems,
		"summary": gin.H{
			"total_month_items": len(items),
			"today_items":       len(todayItems),
			"completed_today":   completedToday,
		},
	})
}

func (h *TaskHandler) GetChildHomeTasks(c *gin.Context) {
	roleIfc, exists := c.Get("user_role")
	if !exists || roleIfc.(string) != string(models.UserRoleChild) {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}

	child, family, location, err := h.loadChildAndFamily(c.GetUint("user_id"))
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, gorm.ErrRecordNotFound) {
			status = http.StatusUnauthorized
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	nowInFamilyTZ := time.Now().In(location)
	startOfDay := time.Date(nowInFamilyTZ.Year(), nowInFamilyTZ.Month(), nowInFamilyTZ.Day(), 0, 0, 0, 0, location)
	endOfDay := startOfDay.Add(24 * time.Hour)
	items, completedCount, err := h.buildChildHomeItemsForRange(family.ID, uint64(child.ID), location, startOfDay, endOfDay, true)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	startOfTomorrow := endOfDay
	endOfTomorrow := startOfTomorrow.Add(24 * time.Hour)
	tomorrowItems, _, err := h.buildChildHomeItemsForRange(family.ID, uint64(child.ID), location, startOfTomorrow, endOfTomorrow, false)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"date":           startOfDay.Format("2006-01-02"),
		"items":          items,
		"tomorrow_date":  startOfTomorrow.Format("2006-01-02"),
		"tomorrow_items": tomorrowItems,
		"summary": gin.H{
			"total":     len(items),
			"completed": completedCount,
			"remaining": len(items) - completedCount,
		},
	})
}

func (h *TaskHandler) GetChildTaskDetail(c *gin.Context) {
	roleIfc, exists := c.Get("user_role")
	if !exists || roleIfc.(string) != string(models.UserRoleChild) {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}

	itemID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid task id"})
		return
	}

	child, _, location, err := h.loadChildAndFamily(c.GetUint("user_id"))
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, gorm.ErrRecordNotFound) {
			status = http.StatusUnauthorized
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	kind := strings.TrimSpace(c.Query("kind"))
	switch kind {
	case "task":
		h.respondWithTaskDetailFromTask(c, itemID, uint64(child.ID), location)
		return
	case "instance":
		h.respondWithTaskDetailFromInstance(c, itemID, uint64(child.ID), location)
		return
	default:
		if h.tryRespondWithTaskDetailFromInstance(c, itemID, uint64(child.ID), location) {
			return
		}
		h.respondWithTaskDetailFromTask(c, itemID, uint64(child.ID), location)
	}
}

func (h *TaskHandler) validateAssignedChild(familyID uint64, taskType models.TaskType, assignedChildID *uint64) error {
	if taskType == models.TaskTypePublic || assignedChildID == nil {
		return nil
	}

	var child models.User
	if err := h.db.Select("id").Where(
		"id = ? AND family_id = ? AND role = ?",
		*assignedChildID,
		familyID,
		models.UserRoleChild,
	).First(&child).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("assigned_child_id is invalid for this family")
		}
		return err
	}

	return nil
}

func (h *TaskHandler) validateTaskRewardInput(familyID uint64, rule *models.TaskRewardRule) error {
	if rule == nil {
		return errors.New("reward rule is required")
	}
	if rule.DirectRewardQty <= 0 {
		return errors.New("direct_reward_qty must be > 0")
	}

	switch rule.RewardMode {
	case models.TaskRewardModeNone:
		if rule.EarnPoints != 0 {
			return errors.New("earn_points must be 0 when reward_mode is NONE")
		}
		if rule.DirectRewardID != nil {
			return errors.New("direct_reward_id must be null when reward_mode is NONE")
		}
	case models.TaskRewardModePoints:
		if rule.EarnPoints <= 0 {
			return errors.New("earn_points must be > 0 when reward_mode is POINTS")
		}
		if rule.DirectRewardID != nil {
			return errors.New("direct_reward_id must be null when reward_mode is POINTS")
		}
	case models.TaskRewardModeDirect:
		if rule.EarnPoints != 0 {
			return errors.New("earn_points must be 0 when reward_mode is DIRECT")
		}
		if rule.DirectRewardID == nil || *rule.DirectRewardID == 0 {
			return errors.New("direct_reward_id is required when reward_mode is DIRECT")
		}
	case models.TaskRewardModeBoth:
		if rule.EarnPoints <= 0 {
			return errors.New("earn_points must be > 0 when reward_mode is BOTH")
		}
		if rule.DirectRewardID == nil || *rule.DirectRewardID == 0 {
			return errors.New("direct_reward_id is required when reward_mode is BOTH")
		}
	default:
		return errors.New("invalid reward_mode")
	}

	if rule.DirectRewardID != nil {
		var reward models.RewardCatalog
		if err := h.db.Select("id").Where("id = ? AND family_id = ? AND is_active = ?", *rule.DirectRewardID, familyID, true).First(&reward).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("direct_reward_id is invalid for this family")
			}
			return err
		}
	}

	return nil
}

func (h *TaskHandler) buildCalendarItems(familyID uint64, location *time.Location, start time.Time, end time.Time) ([]calendarTaskItem, error) {
	startUTC := start.UTC()
	endUTC := end.UTC()

	var instances []models.TaskInstance
	if err := h.db.
		Preload("Task").
		Where("family_id = ? AND scheduled_for >= ? AND scheduled_for < ?", familyID, startUTC, endUTC).
		Order("scheduled_for ASC").
		Find(&instances).Error; err != nil {
		return nil, err
	}

	items := make([]calendarTaskItem, 0, len(instances))
	instanceTaskKeys := make(map[string]struct{}, len(instances))
	for _, instance := range instances {
		if instance.Task == nil {
			continue
		}
		scheduledAt := instance.ScheduledFor.In(location)
		instanceID := instance.ID
		key := buildTaskDayKey(instance.TaskID, scheduledAt)
		instanceTaskKeys[key] = struct{}{}
		items = append(items, calendarTaskItem{
			ID:             instance.ID,
			TaskID:         instance.TaskID,
			TaskInstanceID: &instanceID,
			Title:          instance.Task.Title,
			Type:           string(instance.Task.Type),
			ScheduledAt:    scheduledAt.Format(time.RFC3339),
			Day:            scheduledAt.Day(),
			TimeLabel:      scheduledAt.Format("15:04"),
			Status:         string(instance.State),
			StatusLabel:    mapTaskInstanceStateLabel(instance.State),
		})
	}

	var tasks []models.Task
	if err := h.db.
		Where("family_id = ? AND status = ? AND due_at IS NOT NULL AND due_at >= ? AND due_at < ?", familyID, models.TaskStatusActive, startUTC, endUTC).
		Order("due_at ASC").
		Find(&tasks).Error; err != nil {
		return nil, err
	}

	for _, task := range tasks {
		if task.DueAt == nil {
			continue
		}
		scheduledAt := task.DueAt.In(location)
		key := buildTaskDayKey(task.ID, scheduledAt)
		if _, exists := instanceTaskKeys[key]; exists {
			continue
		}
		items = append(items, calendarTaskItem{
			ID:          task.ID,
			TaskID:      task.ID,
			Title:       task.Title,
			Type:        string(task.Type),
			ScheduledAt: scheduledAt.Format(time.RFC3339),
			Day:         scheduledAt.Day(),
			TimeLabel:   scheduledAt.Format("15:04"),
			Status:      string(task.Status),
			StatusLabel: mapTaskStatusLabel(task.Status),
		})
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].ScheduledAt == items[j].ScheduledAt {
			return items[i].Title < items[j].Title
		}
		return items[i].ScheduledAt < items[j].ScheduledAt
	})

	return items, nil
}

func (h *TaskHandler) buildChildHomeItemsForRange(familyID uint64, childID uint64, location *time.Location, start time.Time, end time.Time, includeUndatedPublic bool) ([]childHomeTaskItem, int, error) {
	startUTC := start.UTC()
	endUTC := end.UTC()

	var instances []models.TaskInstance
	if err := h.db.
		Preload("Task").
		Where("family_id = ? AND scheduled_for >= ? AND scheduled_for < ?", familyID, startUTC, endUTC).
		Order("scheduled_for ASC").
		Find(&instances).Error; err != nil {
		return nil, 0, err
	}

	items := make([]childHomeTaskItem, 0, len(instances))
	instanceTaskIDs := make(map[uint64]struct{}, len(instances))
	completedCount := 0

	for _, instance := range instances {
		if instance.Task == nil || !taskVisibleToChild(instance.Task, childID) {
			continue
		}

		instanceTaskIDs[instance.TaskID] = struct{}{}
		instanceID := instance.ID
		item := childHomeTaskItem{
			ID:             instance.ID,
			TaskID:         instance.TaskID,
			TaskInstanceID: &instanceID,
			Title:          instance.Task.Title,
			Type:           string(instance.Task.Type),
			ScheduledAt:    instance.ScheduledFor.In(location).Format(time.RFC3339),
			TimeLabel:      instance.ScheduledFor.In(location).Format("15:04"),
			Status:         string(instance.State),
			StatusLabel:    mapTaskInstanceStateLabel(instance.State),
		}
		if instance.State == models.TaskInstanceStateDone {
			completedCount++
		}
		items = append(items, item)
	}

	var tasks []models.Task
	taskQuery := h.db.
		Where("family_id = ? AND status = ?", familyID, models.TaskStatusActive)

	if includeUndatedPublic {
		taskQuery = taskQuery.Where(
			"(due_at IS NOT NULL AND due_at >= ? AND due_at < ?) OR (type = ? AND due_at IS NULL)",
			startUTC,
			endUTC,
			models.TaskTypePublic,
		)
	} else {
		taskQuery = taskQuery.Where("due_at IS NOT NULL AND due_at >= ? AND due_at < ?", startUTC, endUTC)
	}

	if err := taskQuery.
		Order("due_at ASC").
		Find(&tasks).Error; err != nil {
		return nil, 0, err
	}

	for _, task := range tasks {
		if !taskVisibleToChild(&task, childID) {
			continue
		}
		if _, exists := instanceTaskIDs[task.ID]; exists {
			continue
		}

		scheduledAt := ""
		timeLabel := "Kapan saja"
		if task.DueAt != nil {
			scheduledAt = task.DueAt.In(location).Format(time.RFC3339)
			timeLabel = task.DueAt.In(location).Format("15:04")
		}

		items = append(items, childHomeTaskItem{
			ID:          task.ID,
			TaskID:      task.ID,
			Title:       task.Title,
			Type:        string(task.Type),
			ScheduledAt: scheduledAt,
			TimeLabel:   timeLabel,
			Status:      string(task.Status),
			StatusLabel: mapTaskStatusLabel(task.Status),
		})
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].ScheduledAt == items[j].ScheduledAt {
			return items[i].Title < items[j].Title
		}
		return items[i].ScheduledAt < items[j].ScheduledAt
	})

	return items, completedCount, nil
}

func (h *TaskHandler) loadParentAndFamily(userID uint) (models.Family, *time.Location, error) {
	var parent models.User
	if err := h.db.Select("id", "family_id", "role").First(&parent, userID).Error; err != nil {
		return models.Family{}, nil, err
	}
	if parent.Role != models.UserRoleParent {
		return models.Family{}, nil, errors.New("forbidden")
	}

	return h.loadFamilyLocation(parent.FamilyID)
}

func (h *TaskHandler) loadChildAndFamily(userID uint) (models.User, models.Family, *time.Location, error) {
	var child models.User
	if err := h.db.Select("id", "family_id", "role").First(&child, userID).Error; err != nil {
		return models.User{}, models.Family{}, nil, err
	}
	if child.Role != models.UserRoleChild {
		return models.User{}, models.Family{}, nil, errors.New("forbidden")
	}

	family, location, err := h.loadFamilyLocation(child.FamilyID)
	if err != nil {
		return models.User{}, models.Family{}, nil, err
	}

	return child, family, location, nil
}

func (h *TaskHandler) respondWithTaskDetailFromTask(c *gin.Context, taskID uint64, childID uint64, location *time.Location) {
	var task models.Task
	if err := h.db.First(&task, taskID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if !taskVisibleToChild(&task, childID) {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}

	response := buildChildTaskDetailFromTask(task, location)
	c.JSON(http.StatusOK, response)
}

func (h *TaskHandler) respondWithTaskDetailFromInstance(c *gin.Context, instanceID uint64, childID uint64, location *time.Location) {
	if response, found, err := h.fetchChildTaskDetailFromInstance(instanceID, childID, location); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	} else if !found {
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		return
	} else {
		c.JSON(http.StatusOK, response)
	}
}

func (h *TaskHandler) tryRespondWithTaskDetailFromInstance(c *gin.Context, instanceID uint64, childID uint64, location *time.Location) bool {
	response, found, err := h.fetchChildTaskDetailFromInstance(instanceID, childID, location)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return true
	}
	if !found {
		return false
	}

	c.JSON(http.StatusOK, response)
	return true
}

func (h *TaskHandler) fetchChildTaskDetailFromInstance(instanceID uint64, childID uint64, location *time.Location) (childTaskDetailResponse, bool, error) {
	var instance models.TaskInstance
	if err := h.db.Preload("Task").First(&instance, instanceID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return childTaskDetailResponse{}, false, nil
		}
		return childTaskDetailResponse{}, false, err
	}
	if instance.Task == nil || !taskVisibleToChild(instance.Task, childID) {
		return childTaskDetailResponse{}, false, nil
	}

	response := buildChildTaskDetailFromInstance(instance, location)
	return response, true, nil
}

func (h *TaskHandler) loadFamilyLocation(familyID uint64) (models.Family, *time.Location, error) {
	var family models.Family
	if err := h.db.Select("id", "timezone").First(&family, familyID).Error; err != nil {
		return models.Family{}, nil, err
	}

	location := time.UTC
	if strings.TrimSpace(family.Timezone) != "" {
		if loadedLocation, err := time.LoadLocation(family.Timezone); err == nil {
			location = loadedLocation
		}
	}

	return family, location, nil
}

func mapTaskInstanceStateLabel(state models.TaskInstanceState) string {
	switch state {
	case models.TaskInstanceStateDone:
		return "Selesai"
	case models.TaskInstanceStateClaimed:
		return "Diambil"
	case models.TaskInstanceStateExpired:
		return "Kedaluwarsa"
	case models.TaskInstanceStateCancelled:
		return "Dibatalkan"
	default:
		return "Belum"
	}
}

func mapTaskStatusLabel(status models.TaskStatus) string {
	switch status {
	case models.TaskStatusArchived:
		return "Arsip"
	default:
		return "Belum"
	}
}

func buildTaskDayKey(taskID uint64, scheduledAt time.Time) string {
	return strings.Join([]string{
		strconv.FormatUint(taskID, 10),
		scheduledAt.Format("2006-01-02"),
	}, ":")
}

func taskVisibleToChild(task *models.Task, childID uint64) bool {
	if task == nil {
		return false
	}

	switch task.Type {
	case models.TaskTypePublic:
		return true
	case models.TaskTypePersonal:
		return task.AssignedChildID != nil && *task.AssignedChildID == childID
	default:
		return false
	}
}

func normalizeDueAtInput(dueAt *time.Time, dueAtLocal *string, familyLocation *time.Location) (*time.Time, error) {
	if dueAtLocal != nil {
		raw := strings.TrimSpace(*dueAtLocal)
		if raw != "" {
			parsedLocal, err := time.ParseInLocation("2006-01-02T15:04", raw, familyLocation)
			if err != nil {
				return nil, errors.New("due_at_local must use YYYY-MM-DDTHH:mm format")
			}
			utc := parsedLocal.UTC()
			return &utc, nil
		}
	}

	if dueAt == nil {
		return nil, nil
	}

	utc := dueAt.UTC()
	return &utc, nil
}

func buildChildTaskDetailFromInstance(instance models.TaskInstance, location *time.Location) childTaskDetailResponse {
	instanceID := instance.ID
	description := (*string)(nil)
	priority := int8(0)
	requiresApproval := false
	title := ""
	taskType := ""
	if instance.Task != nil {
		description = instance.Task.Description
		priority = instance.Task.Priority
		requiresApproval = instance.Task.RequiresApproval
		title = instance.Task.Title
		taskType = string(instance.Task.Type)
	}

	scheduledAt := instance.ScheduledFor.In(location)
	return childTaskDetailResponse{
		ID:               instance.ID,
		TaskID:           instance.TaskID,
		TaskInstanceID:   &instanceID,
		Title:            title,
		Type:             taskType,
		ScheduledAt:      scheduledAt.Format(time.RFC3339),
		TimeLabel:        scheduledAt.Format("15:04"),
		Status:           string(instance.State),
		StatusLabel:      mapTaskInstanceStateLabel(instance.State),
		Description:      description,
		Priority:         priority,
		RequiresApproval: requiresApproval,
	}
}

func buildChildTaskDetailFromTask(task models.Task, location *time.Location) childTaskDetailResponse {
	var scheduledAt time.Time
	timeLabel := "-"
	scheduledAtString := ""
	if task.DueAt != nil {
		scheduledAt = task.DueAt.In(location)
		timeLabel = scheduledAt.Format("15:04")
		scheduledAtString = scheduledAt.Format(time.RFC3339)
	}

	return childTaskDetailResponse{
		ID:               task.ID,
		TaskID:           task.ID,
		Title:            task.Title,
		Type:             string(task.Type),
		ScheduledAt:      scheduledAtString,
		TimeLabel:        timeLabel,
		Status:           string(task.Status),
		StatusLabel:      mapTaskStatusLabel(task.Status),
		Description:      task.Description,
		Priority:         task.Priority,
		RequiresApproval: task.RequiresApproval,
	}
}
