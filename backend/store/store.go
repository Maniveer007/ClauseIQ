package store

import (
	"context"
	"errors"
	"time"

	"docuai/backend/db"
	"docuai/backend/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var (
	ErrSessionNotFound = errors.New("session not found")
	ErrNoDocument      = errors.New("session has no document yet")
	ErrNoQuestionnaire = errors.New("questionnaire not submitted yet")
)

const collection = "sessions"

// Session is the full MongoDB document for one user analysis flow.
type Session struct {
	ID                 string                       `bson:"_id"`
	DocumentName       string                       `bson:"document_name"`
	DocumentText       string                       `bson:"document_text"`
	WordCount          int                          `bson:"word_count"`
	GeneratedQuestions *models.GeneratedQuestions   `bson:"generated_questions,omitempty"`
	Questionnaire      *models.QuestionnaireRequest `bson:"questionnaire,omitempty"`
	Result             *models.AnalysisResult       `bson:"result,omitempty"`
	CreatedAt          time.Time                    `bson:"created_at"`
	UpdatedAt          time.Time                    `bson:"updated_at"`
}

type Store struct {
	col *mongo.Collection
}

func New(database *db.DB) *Store {
	col := database.Collection(collection)

	// TTL index: auto-delete sessions after 24 hours.
	ttlIdx := mongo.IndexModel{
		Keys:    bson.D{{Key: "created_at", Value: 1}},
		Options: options.Index().SetExpireAfterSeconds(86400),
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, _ = col.Indexes().CreateOne(ctx, ttlIdx)

	return &Store{col: col}
}

func (s *Store) Create(ctx context.Context, id, docName, docText string, wordCount int) error {
	_, err := s.col.InsertOne(ctx, Session{
		ID:           id,
		DocumentName: docName,
		DocumentText: docText,
		WordCount:    wordCount,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	})
	return err
}

func (s *Store) Get(ctx context.Context, id string) (*Session, error) {
	var sess Session
	err := s.col.FindOne(ctx, bson.M{"_id": id}).Decode(&sess)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, ErrSessionNotFound
	}
	return &sess, err
}

func (s *Store) SetGeneratedQuestions(ctx context.Context, id string, q *models.GeneratedQuestions) error {
	return s.updateField(ctx, id, bson.M{"generated_questions": q, "updated_at": time.Now()})
}

func (s *Store) SetQuestionnaire(ctx context.Context, id string, q *models.QuestionnaireRequest) error {
	return s.updateField(ctx, id, bson.M{"questionnaire": q, "updated_at": time.Now()})
}

func (s *Store) SetResult(ctx context.Context, id string, r *models.AnalysisResult) error {
	return s.updateField(ctx, id, bson.M{"result": r, "updated_at": time.Now()})
}

func (s *Store) updateField(ctx context.Context, id string, fields bson.M) error {
	res, err := s.col.UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": fields})
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return ErrSessionNotFound
	}
	return nil
}
