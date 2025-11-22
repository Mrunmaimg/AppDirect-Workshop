package handlers

import (
	"net/http"

	"appdirect-workshop/firestore"
	"appdirect-workshop/models"

	"github.com/gin-gonic/gin"
	"google.golang.org/api/iterator"
)

type SpeakerHandler struct {
	fsClient *firestore.Client
}

func NewSpeakerHandler(fsClient *firestore.Client) *SpeakerHandler {
	return &SpeakerHandler{fsClient: fsClient}
}

// GetAll returns all speakers
func (h *SpeakerHandler) GetAll(c *gin.Context) {
	ctx := h.fsClient.GetContext()
	iter := h.fsClient.GetCollection("speakers").Documents(ctx)

	var speakers []models.Speaker
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		var speaker models.Speaker
		if err := doc.DataTo(&speaker); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		speaker.ID = doc.Ref.ID
		speakers = append(speakers, speaker)
	}

	c.JSON(http.StatusOK, speakers)
}

// Create creates a new speaker
func (h *SpeakerHandler) Create(c *gin.Context) {
	var speaker models.Speaker
	if err := c.ShouldBindJSON(&speaker); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if speaker.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Name is required"})
		return
	}

	ctx := h.fsClient.GetContext()
	docRef, _, err := h.fsClient.GetCollection("speakers").Add(ctx, speaker)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	speaker.ID = docRef.ID
	c.JSON(http.StatusCreated, speaker)
}

// Update updates an existing speaker
func (h *SpeakerHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var speaker models.Speaker
	if err := c.ShouldBindJSON(&speaker); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx := h.fsClient.GetContext()
	docRef := h.fsClient.GetCollection("speakers").Doc(id)
	_, err := docRef.Set(ctx, speaker)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	speaker.ID = id
	c.JSON(http.StatusOK, speaker)
}

// Delete deletes a speaker
func (h *SpeakerHandler) Delete(c *gin.Context) {
	id := c.Param("id")

	ctx := h.fsClient.GetContext()
	_, err := h.fsClient.GetCollection("speakers").Doc(id).Delete(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Speaker deleted successfully"})
}

