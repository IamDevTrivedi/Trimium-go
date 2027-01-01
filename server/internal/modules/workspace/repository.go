package workspace

import (
	"context"
	"errors"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/database"
)

type workspace struct {
	ID          string
	Name        string
	Description string
	CreatedBy   string
	CreatedAt   int64
	UpdatedAt   int64
}

type workspaceMember struct {
	WorkspaceID string
	UserID      string
	Role        string
	CreatedAt   int64
	UpdatedAt   int64
}

type workspaceEvent struct {
	WorkspaceID string
	Event       string
	ActorID     string
	Data        map[string]any
	CreatedAt   int64
}

// workspaceWithRole is one workspace as one of its members sees it.
type workspaceWithRole struct {
	workspace
	Role string
}

// The MongoDB form of the records above. Only the repository works with these.
type workspaceDocument struct {
	ID          bson.ObjectID `bson:"_id"`
	Name        string        `bson:"name"`
	Description string        `bson:"description"`
	CreatedBy   bson.ObjectID `bson:"created_by"`
	CreatedAt   int64         `bson:"created_at"`
	UpdatedAt   int64         `bson:"updated_at"`
}

type workspaceMemberDocument struct {
	ID          bson.ObjectID `bson:"_id"`
	WorkspaceID bson.ObjectID `bson:"workspace_id"`
	UserID      bson.ObjectID `bson:"user_id"`
	Role        string        `bson:"role"`
	CreatedAt   int64         `bson:"created_at"`
	UpdatedAt   int64         `bson:"updated_at"`
}

type workspaceEventDocument struct {
	ID          bson.ObjectID `bson:"_id"`
	WorkspaceID bson.ObjectID `bson:"workspace_id"`
	Event       string        `bson:"event"`
	ActorID     bson.ObjectID `bson:"actor_id"`
	Data        bson.M        `bson:"data,omitempty"`
	CreatedAt   int64         `bson:"created_at"`
}

type Repository interface {
	InTransaction(ctx context.Context, fn func(ctx context.Context) error) error
	NewWorkspaceID() string
	CreateWorkspace(ctx context.Context, w workspace) error
	CreateMember(ctx context.Context, m workspaceMember) error
	CreateEvent(ctx context.Context, e workspaceEvent) error
	TouchMember(ctx context.Context, workspaceID, userID string) (*workspaceMember, error)
	UpdateWorkspace(ctx context.Context, workspaceID, name, description string, updatedAt int64) (*workspace, error)
	CountWorkspacesOfUser(ctx context.Context, userID string) (int64, error)
	ListWorkspacesOfUser(ctx context.Context, userID string, skip, limit int) ([]workspaceWithRole, error)
}

type repository struct {
	redis *database.Redis
	mongo *database.Mongo
	s3    *database.S3
}

func NewRepository(redis *database.Redis, mongo *database.Mongo, s3 *database.S3) Repository {
	return &repository{
		redis: redis,
		mongo: mongo,
		s3:    s3,
	}
}

// InTransaction runs fn inside a MongoDB transaction and runs fn again when MongoDB asks for a retry, so fn must be safe to repeat.
func (r *repository) InTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	return r.mongo.InTransaction(ctx, fn)
}

func (r *repository) NewWorkspaceID() string {
	return bson.NewObjectID().Hex()
}

func (r *repository) CreateWorkspace(ctx context.Context, w workspace) error {
	id, err := bson.ObjectIDFromHex(w.ID)
	if err != nil {
		return fmt.Errorf("workspace: parse object id: %w", err)
	}

	createdBy, err := bson.ObjectIDFromHex(w.CreatedBy)
	if err != nil {
		return fmt.Errorf("workspace: parse object id: %w", err)
	}

	doc := workspaceDocument{
		ID:          id,
		Name:        w.Name,
		Description: w.Description,
		CreatedBy:   createdBy,
		CreatedAt:   w.CreatedAt,
		UpdatedAt:   w.UpdatedAt,
	}

	if _, err := r.mongo.Collection(database.WorkspacesCollection).InsertOne(ctx, doc); err != nil {
		return fmt.Errorf("workspace: create workspace: %w", err)
	}

	return nil
}

func (r *repository) CreateMember(ctx context.Context, m workspaceMember) error {
	workspaceID, err := bson.ObjectIDFromHex(m.WorkspaceID)
	if err != nil {
		return fmt.Errorf("workspace: parse object id: %w", err)
	}

	userID, err := bson.ObjectIDFromHex(m.UserID)
	if err != nil {
		return fmt.Errorf("workspace: parse object id: %w", err)
	}

	doc := workspaceMemberDocument{
		ID:          bson.NewObjectID(),
		WorkspaceID: workspaceID,
		UserID:      userID,
		Role:        m.Role,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}

	if _, err := r.mongo.Collection(database.WorkspaceMembersCollection).InsertOne(ctx, doc); err != nil {
		return fmt.Errorf("workspace: create member: %w", err)
	}

	return nil
}

func (r *repository) CreateEvent(ctx context.Context, e workspaceEvent) error {
	workspaceID, err := bson.ObjectIDFromHex(e.WorkspaceID)
	if err != nil {
		return fmt.Errorf("workspace: parse object id: %w", err)
	}

	actorID, err := bson.ObjectIDFromHex(e.ActorID)
	if err != nil {
		return fmt.Errorf("workspace: parse object id: %w", err)
	}

	var data bson.M
	if e.Data != nil {
		data = bson.M(e.Data)
	}

	doc := workspaceEventDocument{
		ID:          bson.NewObjectID(),
		WorkspaceID: workspaceID,
		Event:       e.Event,
		ActorID:     actorID,
		Data:        data,
		CreatedAt:   e.CreatedAt,
	}

	if _, err := r.mongo.Collection(database.WorkspaceEventsCollection).InsertOne(ctx, doc); err != nil {
		return fmt.Errorf("workspace: create event: %w", err)
	}

	return nil
}

// TouchMember raises updated_at of the member row by one and lowers it back, and returns the row as it was, or nil when the user is not in the workspace. Inside a transaction the two writes make MongoDB start the transaction over when the row changed meanwhile, because a write that would leave a row identical is skipped.
func (r *repository) TouchMember(ctx context.Context, workspaceID, userID string) (*workspaceMember, error) {
	workspaceObjectID, err := bson.ObjectIDFromHex(workspaceID)
	if err != nil {
		return nil, fmt.Errorf("workspace: parse object id: %w", err)
	}

	userObjectID, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return nil, fmt.Errorf("workspace: parse object id: %w", err)
	}

	filter := bson.M{"workspace_id": workspaceObjectID, "user_id": userObjectID}

	var doc workspaceMemberDocument

	err = r.mongo.Collection(database.WorkspaceMembersCollection).FindOneAndUpdate(ctx, filter, bson.M{"$inc": bson.M{"updated_at": 1}}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("workspace: touch member: %w", err)
	}

	if _, err := r.mongo.Collection(database.WorkspaceMembersCollection).UpdateOne(ctx, filter, bson.M{"$inc": bson.M{"updated_at": -1}}); err != nil {
		return nil, fmt.Errorf("workspace: touch member: %w", err)
	}

	return &workspaceMember{
		WorkspaceID: doc.WorkspaceID.Hex(),
		UserID:      doc.UserID.Hex(),
		Role:        doc.Role,
		CreatedAt:   doc.CreatedAt,
		UpdatedAt:   doc.UpdatedAt,
	}, nil
}

// UpdateWorkspace sets the name and the description of a workspace. It returns the workspace as it was before, or nil when there is no such workspace.
func (r *repository) UpdateWorkspace(ctx context.Context, workspaceID, name, description string, updatedAt int64) (*workspace, error) {
	workspaceObjectID, err := bson.ObjectIDFromHex(workspaceID)
	if err != nil {
		return nil, fmt.Errorf("workspace: parse object id: %w", err)
	}

	var doc workspaceDocument

	err = r.mongo.Collection(database.WorkspacesCollection).FindOneAndUpdate(
		ctx,
		bson.M{"_id": workspaceObjectID},
		bson.M{"$set": bson.M{
			"name":        name,
			"description": description,
			"updated_at":  updatedAt,
		}},
	).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("workspace: update workspace: %w", err)
	}

	before := newWorkspace(doc)

	return &before, nil
}

// CountWorkspacesOfUser counts the workspaces the user is a member of.
func (r *repository) CountWorkspacesOfUser(ctx context.Context, userID string) (int64, error) {
	userObjectID, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return 0, fmt.Errorf("workspace: parse object id: %w", err)
	}

	count, err := r.mongo.Collection(database.WorkspaceMembersCollection).CountDocuments(ctx, bson.M{"user_id": userObjectID})
	if err != nil {
		return 0, fmt.Errorf("workspace: count workspaces of user: %w", err)
	}

	return count, nil
}

// ListWorkspacesOfUser lists the workspaces the user joined most recently first, each with the role of the user in it. A workspace that no longer exists is left out.
func (r *repository) ListWorkspacesOfUser(ctx context.Context, userID string, skip, limit int) ([]workspaceWithRole, error) {
	userObjectID, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return nil, fmt.Errorf("workspace: parse object id: %w", err)
	}

	cursor, err := r.mongo.Collection(database.WorkspaceMembersCollection).Find(ctx, bson.M{"user_id": userObjectID}, options.Find().
		SetSort(bson.D{{Key: "created_at", Value: -1}, {Key: "_id", Value: -1}}).
		SetSkip(int64(skip)).
		SetLimit(int64(limit)))
	if err != nil {
		return nil, fmt.Errorf("workspace: find members: %w", err)
	}

	var memberDocs []workspaceMemberDocument
	if err := cursor.All(ctx, &memberDocs); err != nil {
		return nil, fmt.Errorf("workspace: read members: %w", err)
	}

	workspaceIDs := make([]bson.ObjectID, 0, len(memberDocs))
	for _, doc := range memberDocs {
		workspaceIDs = append(workspaceIDs, doc.WorkspaceID)
	}
	if len(workspaceIDs) == 0 {
		return nil, nil
	}

	cursor, err = r.mongo.Collection(database.WorkspacesCollection).Find(ctx, bson.M{"_id": bson.M{"$in": workspaceIDs}})
	if err != nil {
		return nil, fmt.Errorf("workspace: find workspaces: %w", err)
	}

	var workspaceDocs []workspaceDocument
	if err := cursor.All(ctx, &workspaceDocs); err != nil {
		return nil, fmt.Errorf("workspace: read workspaces: %w", err)
	}

	found := make(map[bson.ObjectID]workspace, len(workspaceDocs))
	for _, doc := range workspaceDocs {
		found[doc.ID] = newWorkspace(doc)
	}

	workspaces := make([]workspaceWithRole, 0, len(memberDocs))
	for _, doc := range memberDocs {
		w, ok := found[doc.WorkspaceID]
		if !ok {
			continue
		}

		workspaces = append(workspaces, workspaceWithRole{workspace: w, Role: doc.Role})
	}

	return workspaces, nil
}

// newWorkspace states a workspace document as a record.
func newWorkspace(doc workspaceDocument) workspace {
	return workspace{
		ID:          doc.ID.Hex(),
		Name:        doc.Name,
		Description: doc.Description,
		CreatedBy:   doc.CreatedBy.Hex(),
		CreatedAt:   doc.CreatedAt,
		UpdatedAt:   doc.UpdatedAt,
	}
}
