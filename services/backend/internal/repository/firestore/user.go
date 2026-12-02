package firestore

import (
	"context"
	"strings"
	"time"

	fs "cloud.google.com/go/firestore"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/edgorman/webapp-template/services/backend/internal/entity"
	"github.com/edgorman/webapp-template/services/backend/internal/repository"
)

type userDocument struct {
	Username  string    `firestore:"username"`
	Bio       string    `firestore:"bio"`
	CreatedAt time.Time `firestore:"createdAt"`
	UpdatedAt time.Time `firestore:"updatedAt"`
}

type usernameDocument struct {
	UserID string `firestore:"userId"`
}

func userToDocument(user entity.User) userDocument {
	return userDocument{
		Username:  user.Username,
		Bio:       user.Bio,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}

func (d userDocument) toEntity(id string) entity.User {
	return entity.User{
		ID:        id,
		Username:  d.Username,
		Bio:       d.Bio,
		CreatedAt: d.CreatedAt,
		UpdatedAt: d.UpdatedAt,
	}
}

func documentToUser(doc *fs.DocumentSnapshot) (entity.User, error) {
	var stored userDocument
	if err := doc.DataTo(&stored); err != nil {
		return entity.User{}, err
	}
	return stored.toEntity(doc.Ref.ID), nil
}

var _ repository.UserRepository = (*UserRepository)(nil)

type UserRepository struct {
	client    *fs.Client
	users     *fs.CollectionRef
	usernames *fs.CollectionRef
}

func NewUserRepository(client *fs.Client) *UserRepository {
	return &UserRepository{
		client:    client,
		users:     client.Collection("users"),
		usernames: client.Collection("usernames"),
	}
}

func (r *UserRepository) Get(ctx context.Context, id string) (entity.User, error) {
	doc, err := r.users.Doc(id).Get(ctx)
	if status.Code(err) == codes.NotFound {
		return entity.User{}, repository.ErrNotFound
	}
	if err != nil {
		return entity.User{}, err
	}
	return documentToUser(doc)
}

func (r *UserRepository) GetMany(ctx context.Context, ids []string) (map[string]entity.User, error) {
	seen := make(map[string]bool, len(ids))
	refs := make([]*fs.DocumentRef, 0, len(ids))
	for _, id := range ids {
		if id != "" && !strings.Contains(id, "/") && !seen[id] {
			seen[id] = true
			refs = append(refs, r.users.Doc(id))
		}
	}
	users := make(map[string]entity.User, len(refs))
	if len(refs) == 0 {
		return users, nil
	}

	docs, err := r.client.GetAll(ctx, refs)
	if err != nil {
		return nil, err
	}
	for _, doc := range docs {
		if !doc.Exists() {
			continue
		}
		user, err := documentToUser(doc)
		if err != nil {
			return nil, err
		}
		users[user.ID] = user
	}
	return users, nil
}

func (r *UserRepository) GetByUsername(ctx context.Context, username string) (entity.User, error) {
	key := strings.ToLower(strings.TrimSpace(username))
	if key == "" {
		return entity.User{}, repository.ErrNotFound
	}

	claim, err := r.usernames.Doc(key).Get(ctx)
	if status.Code(err) == codes.NotFound {
		return entity.User{}, repository.ErrNotFound
	}
	if err != nil {
		return entity.User{}, err
	}

	var held usernameDocument
	if err := claim.DataTo(&held); err != nil {
		return entity.User{}, err
	}
	return r.Get(ctx, held.UserID)
}

func (r *UserRepository) Put(ctx context.Context, user entity.User) (entity.User, error) {
	user, err := user.Normalized()
	if err != nil {
		return entity.User{}, err
	}

	now := time.Now().UTC()
	key := user.UsernameKey()

	// Firestore transactions must do every read before any write.
	err = r.client.RunTransaction(ctx, func(ctx context.Context, tx *fs.Transaction) error {
		var current userDocument
		stored, err := tx.Get(r.users.Doc(user.ID))
		switch {
		case status.Code(err) == codes.NotFound:
		case err != nil:
			return err
		default:
			if err := stored.DataTo(&current); err != nil {
				return err
			}
		}

		previous := strings.ToLower(current.Username)
		claiming := key != previous
		if claiming {
			claim, err := tx.Get(r.usernames.Doc(key))
			switch {
			case status.Code(err) == codes.NotFound:
			case err != nil:
				return err
			default:
				var held usernameDocument
				if err := claim.DataTo(&held); err != nil {
					return err
				}
				if held.UserID != user.ID {
					return repository.ErrUsernameTaken
				}
			}
		}

		user.CreatedAt = current.CreatedAt
		if user.CreatedAt.IsZero() {
			user.CreatedAt = now
		}
		user.UpdatedAt = now

		if claiming {
			if err := tx.Set(r.usernames.Doc(key), usernameDocument{UserID: user.ID}); err != nil {
				return err
			}
			if previous != "" {
				if err := tx.Delete(r.usernames.Doc(previous)); err != nil {
					return err
				}
			}
		}
		return tx.Set(r.users.Doc(user.ID), userToDocument(user))
	})
	if err != nil {
		return entity.User{}, err
	}
	return user, nil
}

func (r *UserRepository) Delete(ctx context.Context, id string) error {
	return r.client.RunTransaction(ctx, func(ctx context.Context, tx *fs.Transaction) error {
		stored, err := tx.Get(r.users.Doc(id))
		if status.Code(err) == codes.NotFound {
			return nil
		}
		if err != nil {
			return err
		}

		var current userDocument
		if err := stored.DataTo(&current); err != nil {
			return err
		}

		if key := strings.ToLower(current.Username); key != "" {
			if err := tx.Delete(r.usernames.Doc(key)); err != nil {
				return err
			}
		}
		return tx.Delete(r.users.Doc(id))
	})
}
