package handlers

import (
	"net/http"

	"appdirect-workshop/firestore"
	"appdirect-workshop/models"

	"github.com/gin-gonic/gin"
	"google.golang.org/api/iterator"
)

type SessionHandler struct {
	fsClient *firestore.Client
}

func NewSessionHandler(fsClient *firestore.Client) *SessionHandler {
	return &SessionHandler{fsClient: fsClient}
}

// GetAll returns all sessions with speaker details
func (h *SessionHandler) GetAll(c *gin.Context) {
	ctx := h.fsClient.GetContext()

	// Get all sessions
	sessionsIter := h.fsClient.GetCollection("sessions").Documents(ctx)
	var sessions []models.Session
	sessionMap := make(map[string]*models.Session)

	for {
		doc, err := sessionsIter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		var session models.Session
		if err := doc.DataTo(&session); err != nil {
			continue
		}
		session.ID = doc.Ref.ID
		sessions = append(sessions, session)
		sessionMap[session.ID] = &sessions[len(sessions)-1]
	}

	// Get all speakers and populate session speaker details
	speakersIter := h.fsClient.GetCollection("speakers").Documents(ctx)
	speakerMap := make(map[string]*models.Speaker)

	for {
		doc, err := speakersIter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			continue
		}

		var speaker models.Speaker
		if err := doc.DataTo(&speaker); err != nil {
			continue
		}
		speaker.ID = doc.Ref.ID
		speakerMap[speaker.ID] = &speaker
	}

	// Attach speakers to sessions
	for i := range sessions {
		if speaker, ok := speakerMap[sessions[i].SpeakerID]; ok {
			sessions[i].Speaker = speaker
		}
	}

	c.JSON(http.StatusOK, sessions)
}

// Create creates a new session
func (h *SessionHandler) Create(c *gin.Context) {
	var session models.Session
	if err := c.ShouldBindJSON(&session); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if session.Title == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Title is required"})
		return
	}

	ctx := h.fsClient.GetContext()
	docRef, _, err := h.fsClient.GetCollection("sessions").Add(ctx, session)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	session.ID = docRef.ID
	c.JSON(http.StatusCreated, session)
}

// Update updates an existing session
func (h *SessionHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var session models.Session
	if err := c.ShouldBindJSON(&session); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx := h.fsClient.GetContext()
	docRef := h.fsClient.GetCollection("sessions").Doc(id)
	_, err := docRef.Set(ctx, session)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	session.ID = id
	c.JSON(http.StatusOK, session)
}

// Delete deletes a session
func (h *SessionHandler) Delete(c *gin.Context) {
	id := c.Param("id")

	ctx := h.fsClient.GetContext()
	_, err := h.fsClient.GetCollection("sessions").Doc(id).Delete(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Session deleted successfully"})
}

