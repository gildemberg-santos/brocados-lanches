package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/brocados-lanches/api/internal/domain"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// CollectionPushSubscriptions guarda inscrições Web Push. Os endpoints e chaves
// são dados do dispositivo; nunca são expostos em log ou auditoria.
const CollectionPushSubscriptions = "push_subscriptions"

type pushSubscriptionDocument struct {
	ID              bson.ObjectID `bson:"_id,omitempty"`
	Kind            string        `bson:"kind"`
	AdminUserID     string        `bson:"adminUserId,omitempty"`
	AccessTokenHash string        `bson:"accessTokenHash,omitempty"`
	Endpoint        string        `bson:"endpoint"`
	P256DH          string        `bson:"p256dh"`
	Auth            string        `bson:"auth"`
	CreatedAt       time.Time     `bson:"createdAt"`
	UpdatedAt       time.Time     `bson:"updatedAt"`
	LastSuccessAt   *time.Time    `bson:"lastSuccessAt,omitempty"`
	LastErrorAt     *time.Time    `bson:"lastErrorAt,omitempty"`
}

// EnsurePushSubscriptionIndexes cria índices de forma idempotente.
func EnsurePushSubscriptionIndexes(ctx context.Context, database *mongo.Database) error {
	if database == nil {
		return errors.New("mongo database is required")
	}
	indexes := []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "endpoint", Value: 1}},
			Options: options.Index().SetName("push_subscriptions_endpoint_unique").SetUnique(true),
		},
		{
			Keys:    bson.D{{Key: "kind", Value: 1}, {Key: "adminUserId", Value: 1}},
			Options: options.Index().SetName("push_subscriptions_kind_admin_user"),
		},
		{
			Keys:    bson.D{{Key: "kind", Value: 1}, {Key: "accessTokenHash", Value: 1}},
			Options: options.Index().SetName("push_subscriptions_kind_access_token_hash"),
		},
	}
	if _, err := database.Collection(CollectionPushSubscriptions).Indexes().CreateMany(ctx, indexes); err != nil {
		return fmt.Errorf("create push subscription indexes: %w", err)
	}
	return nil
}

// PushSubscriptionRepository persiste inscrições Web Push.
type PushSubscriptionRepository struct {
	collection *mongo.Collection
}

// NewPushSubscriptionRepository vincula o repositório ao banco.
func NewPushSubscriptionRepository(database *mongo.Database) (*PushSubscriptionRepository, error) {
	if database == nil {
		return nil, errors.New("mongo database is required")
	}
	return &PushSubscriptionRepository{collection: database.Collection(CollectionPushSubscriptions)}, nil
}

// Upsert grava ou atualiza a inscrição pelo endpoint. O endpoint é único para
// evitar duplicatas quando o navegador renova a inscrição.
func (r *PushSubscriptionRepository) Upsert(ctx context.Context, subscription domain.PushSubscription) error {
	now := subscription.UpdatedAt.UTC()
	if now.IsZero() {
		now = time.Now().UTC()
	}
	createdAt := subscription.CreatedAt.UTC()
	if createdAt.IsZero() {
		createdAt = now
	}
	filter := bson.D{{Key: "endpoint", Value: subscription.Endpoint}}
	update := bson.D{
		{Key: "$set", Value: bson.D{
			{Key: "kind", Value: subscription.Kind},
			{Key: "adminUserId", Value: subscription.AdminUserID},
			{Key: "accessTokenHash", Value: subscription.AccessTokenHash},
			{Key: "endpoint", Value: subscription.Endpoint},
			{Key: "p256dh", Value: subscription.P256DH},
			{Key: "auth", Value: subscription.Auth},
			{Key: "updatedAt", Value: now},
		}},
		{Key: "$setOnInsert", Value: bson.D{
			{Key: "createdAt", Value: createdAt},
		}},
	}
	opts := options.UpdateOne().SetUpsert(true)
	if _, err := r.collection.UpdateOne(ctx, filter, update, opts); err != nil {
		return fmt.Errorf("upsert push subscription: %w", err)
	}
	return nil
}

// DeleteByEndpoint remove a inscrição do endpoint informado.
func (r *PushSubscriptionRepository) DeleteByEndpoint(ctx context.Context, endpoint string) error {
	if _, err := r.collection.DeleteOne(ctx, bson.D{{Key: "endpoint", Value: endpoint}}); err != nil {
		return fmt.Errorf("delete push subscription: %w", err)
	}
	return nil
}

// DeleteByEndpointAndAdmin remove apenas se o endpoint pertencer ao admin.
func (r *PushSubscriptionRepository) DeleteByEndpointAndAdmin(ctx context.Context, endpoint, adminUserID string) error {
	_, err := r.collection.DeleteOne(ctx, bson.D{
		{Key: "endpoint", Value: endpoint},
		{Key: "kind", Value: domain.PushSubscriptionKindAdmin},
		{Key: "adminUserId", Value: adminUserID},
	})
	if err != nil {
		return fmt.Errorf("delete admin push subscription: %w", err)
	}
	return nil
}

// DeleteByEndpointAndAccessTokenHash remove apenas se o endpoint pertencer ao token.
func (r *PushSubscriptionRepository) DeleteByEndpointAndAccessTokenHash(ctx context.Context, endpoint, accessTokenHash string) error {
	_, err := r.collection.DeleteOne(ctx, bson.D{
		{Key: "endpoint", Value: endpoint},
		{Key: "kind", Value: domain.PushSubscriptionKindPublic},
		{Key: "accessTokenHash", Value: accessTokenHash},
	})
	if err != nil {
		return fmt.Errorf("delete public push subscription: %w", err)
	}
	return nil
}

// ListAdmin devolve inscrições administrativas.
func (r *PushSubscriptionRepository) ListAdmin(ctx context.Context) ([]domain.PushSubscription, error) {
	return r.listByFilter(ctx, bson.D{{Key: "kind", Value: domain.PushSubscriptionKindAdmin}})
}

// ListByAccessTokenHash devolve inscrições públicas do token de histórico.
func (r *PushSubscriptionRepository) ListByAccessTokenHash(ctx context.Context, accessTokenHash string) ([]domain.PushSubscription, error) {
	return r.listByFilter(ctx, bson.D{
		{Key: "kind", Value: domain.PushSubscriptionKindPublic},
		{Key: "accessTokenHash", Value: accessTokenHash},
	})
}

func (r *PushSubscriptionRepository) listByFilter(ctx context.Context, filter bson.D) ([]domain.PushSubscription, error) {
	cursor, err := r.collection.Find(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("list push subscriptions: %w", err)
	}
	defer func() { _ = cursor.Close(ctx) }()

	var items []domain.PushSubscription
	for cursor.Next(ctx) {
		var document pushSubscriptionDocument
		if err := cursor.Decode(&document); err != nil {
			return nil, fmt.Errorf("decode push subscription: %w", err)
		}
		items = append(items, document.toDomain())
	}
	if err := cursor.Err(); err != nil {
		return nil, fmt.Errorf("iterate push subscriptions: %w", err)
	}
	return items, nil
}

// MarkSuccess registra envio bem-sucedido.
func (r *PushSubscriptionRepository) MarkSuccess(ctx context.Context, endpoint string, at time.Time) error {
	_, err := r.collection.UpdateOne(ctx, bson.D{{Key: "endpoint", Value: endpoint}}, bson.D{{Key: "$set", Value: bson.D{{Key: "lastSuccessAt", Value: at.UTC()}, {Key: "updatedAt", Value: at.UTC()}}}})
	if err != nil {
		return fmt.Errorf("mark push subscription success: %w", err)
	}
	return nil
}

// MarkError registra falha de envio.
func (r *PushSubscriptionRepository) MarkError(ctx context.Context, endpoint string, at time.Time) error {
	_, err := r.collection.UpdateOne(ctx, bson.D{{Key: "endpoint", Value: endpoint}}, bson.D{{Key: "$set", Value: bson.D{{Key: "lastErrorAt", Value: at.UTC()}, {Key: "updatedAt", Value: at.UTC()}}}})
	if err != nil {
		return fmt.Errorf("mark push subscription error: %w", err)
	}
	return nil
}

func (d pushSubscriptionDocument) toDomain() domain.PushSubscription {
	return domain.PushSubscription{
		ID:              d.ID.Hex(),
		Kind:            d.Kind,
		AdminUserID:     d.AdminUserID,
		AccessTokenHash: d.AccessTokenHash,
		Endpoint:        d.Endpoint,
		P256DH:          d.P256DH,
		Auth:            d.Auth,
		CreatedAt:       d.CreatedAt.UTC(),
		UpdatedAt:       d.UpdatedAt.UTC(),
		LastSuccessAt:   d.LastSuccessAt,
		LastErrorAt:     d.LastErrorAt,
	}
}
