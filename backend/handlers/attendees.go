package handlers

import (
	"net/http"

	"appdirect-workshop/firestore"
	"appdirect-workshop/models"

	"github.com/gin-gonic/gin"
	"google.golang.org/api/iterator"
)

type AttendeeHandler struct {
	fsClient *firestore.Client
}

func NewAttendeeHandler(fsClient *firestore.Client) *AttendeeHandler {
	return &AttendeeHandler{fsClient: fsClient}
}

// GetCount returns the total count of attendees
func (h *AttendeeHandler) GetCount(c *gin.Context) {
	ctx := h.fsClient.GetContext()
	iter := h.fsClient.GetCollection("attendees").Documents(ctx)

	count := 0
	for {
		_, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		count++
	}

	c.JSON(http.StatusOK, models.CountResponse{Count: count})
}

// GetAll returns all attendees (admin only)
func (h *AttendeeHandler) GetAll(c *gin.Context) {
	ctx := h.fsClient.GetContext()
	iter := h.fsClient.GetCollection("attendees").Documents(ctx)

	var attendees []models.Attendee
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		var attendee models.Attendee
		if err := doc.DataTo(&attendee); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		attendee.ID = doc.Ref.ID
		attendees = append(attendees, attendee)
	}

	c.JSON(http.StatusOK, attendees)
}

// Create registers a new attendee
func (h *AttendeeHandler) Create(c *gin.Context) {
	var attendee models.Attendee
	if err := c.ShouldBindJSON(&attendee); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate required fields
	if attendee.Name == "" || attendee.Email == "" || attendee.Designation == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Name, email, and designation are required"})
		return
	}

	ctx := h.fsClient.GetContext()
	docRef, _, err := h.fsClient.GetCollection("attendees").Add(ctx, attendee)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	attendee.ID = docRef.ID
	c.JSON(http.StatusCreated, attendee)
}

// GetByDesignation returns count breakdown by designation
func (h *AttendeeHandler) GetByDesignation(c *gin.Context) {
	ctx := h.fsClient.GetContext()
	iter := h.fsClient.GetCollection("attendees").Documents(ctx)

	designationMap := make(map[string]int)
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		var attendee models.Attendee
		if err := doc.DataTo(&attendee); err != nil {
			continue
		}
		designationMap[attendee.Designation]++
	}

	var result []models.DesignationCount
	for designation, count := range designationMap {
		result = append(result, models.DesignationCount{
			Designation: designation,
			Count:       count,
		})
	}

	c.JSON(http.StatusOK, result)
}

