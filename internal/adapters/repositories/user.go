package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	repoInterface "helix-api/internal/interfaces/repositories"
	"helix-api/internal/models"

	"gorm.io/gorm"
)

type UserRepo struct {
	base repoInterface.BaseRepository
}

type UserCursor struct {
	Cursor
	CreatedAt *time.Time `json:"created_at,omitempty"`
	ID        string     `json:"id"`
	OrderBy   string     `json:"order_by"`
	OrderDir  string     `json:"order_dir"`
}

const (
	userPageCap = 10
)

var userOrderOptions = map[string]struct{}{
	"created_at": {},
}

var orderDirOptions = map[string]struct{}{
	repoInterface.OrderDirectionAsc:  {},
	repoInterface.OrderDirectionDesc: {},
}

func NewUserRepo(base repoInterface.BaseRepository) repoInterface.UserRepository {
	return &UserRepo{
		base: base,
	}
}

func (u *UserRepo) CreateUser(ctx context.Context, user models.User) (*models.User, error) {
	db := u.base.GetDb(ctx) // use GetDb so a session retrieved when in a transaction
	if err := db.WithContext(ctx).Create(&user).Error; err != nil {
		if errors.Is(gorm.ErrDuplicatedKey, err) {
			return nil, repoInterface.ErrDuplicateUser // TODO: set TranslateError to true in db setup
		}
		return nil, err
	}

	return &user, nil
}

func (u *UserRepo) ListUsers(ctx context.Context, filter *repoInterface.ListUserFilter, opts *repoInterface.ListUserOption) ([]*models.User, *repoInterface.PageResponse, error) {
	db := u.base.GetDb(ctx)
	var users []*models.User

	q := db.WithContext(ctx)

	var cursor UserCursor
	limit := userPageCap
	if opts != nil {
		if opts.IncludeMember {
			q.Preload("ProjectMembers")
		}
		orderBy := "created_at"
		orderDir := repoInterface.OrderDirectionAsc
		op := ">="
		// if order is present in request
		// check if present in cursor
		// if present in cursor override
		// else use order directly for query

		if opts.Cursor != nil {
			reqCursor, err := Decode(*opts.Cursor, UserCursor{})
			if err != nil {
				return nil, nil, err
			}
			if opts.OrderBy != nil && opts.OrderDir != nil {
				if *opts.OrderBy != reqCursor.OrderBy || *opts.OrderDir != reqCursor.OrderDir {
					reqCursor.OrderBy = *opts.OrderBy
					reqCursor.OrderDir = *opts.OrderDir
				}
			}
			cursor = *reqCursor
		} else {
			if opts.OrderBy != nil && opts.OrderDir != nil {
				if _, ok := userOrderOptions[*opts.OrderBy]; !ok {
					return nil, nil, repoInterface.ErrInvalidOrderBy
				}
				if _, ok := orderDirOptions[*opts.OrderDir]; !ok {
					return nil, nil, repoInterface.ErrInvalidOrderDir
				}
			}
			cursor = UserCursor{
				OrderBy:  orderBy,
				OrderDir: orderDir,
			}
		}
		if cursor.CreatedAt != nil {
			q.Where(fmt.Sprintf("created_at %s ?", op), *cursor.CreatedAt)
		}
		q.Where(fmt.Sprintf("id %s ?", op), cursor.ID)
		if opts.Limit > 0 && opts.Limit <= userPageCap {
			limit = int(opts.Limit)
			q.Limit(limit + 1)
		}
	}
	if err := q.Find(&users).Error; err != nil {
		return nil, nil, err
	}
	var count int64
	if err := q.Count(&count).Error; err != nil {
		return nil, nil, err
	}

	if len(users) > limit {
		nextItem := users[limit+1]
		cursor.CreatedAt = &nextItem.CreatedAt
		cursor.ID = nextItem.ID.String()
	}
	pageResponse := &repoInterface.PageResponse{
		Total:  int(count),
		Cursor: cursor.Encode(),
	}
	return users, pageResponse, nil
}

func (u *UserRepo) GetUserByID(ctx context.Context, id uuid.UUID, opts *repoInterface.UserOption) (*models.User, error) {
	db := u.base.GetDb(ctx)
	q := db.WithContext(ctx).Where("id = ?", id.String())
	if opts != nil {
		if opts.SelectPassword {
			q.Select("id", "email", "first_name", "last_name", "password_hash", "memberships")
		}
		if opts.IncludeMember {
			q.Preload("ProjectMembers")
		}
	}
	var user models.User
	if err := q.First(&user).Error; err != nil {
		if errors.Is(gorm.ErrRecordNotFound, err) {
			return nil, repoInterface.ErrRecordNotFound
		}
		return nil, err
	}
	return &user, nil
}

func (u *UserRepo) GetUserByEmail(ctx context.Context, email string, opts *repoInterface.UserOption) (*models.User, error) {
	db := u.base.GetDb(ctx)
	fmt.Println("got db in user repo:", db)
	q := db.WithContext(ctx).Where("email = ?", email)
	if opts != nil {
		if opts.SelectPassword {
			q.Select("id", "email", "first_name", "last_name", "password_hash", "memberships")
		}
		if opts.IncludeMember {
			q.Preload("ProjectMembers")
		}
	}
	var user models.User
	if err := q.First(&user).Error; err != nil {
		if errors.Is(gorm.ErrRecordNotFound, err) {
			return nil, repoInterface.ErrRecordNotFound
		}
		return nil, err
	}
	return &user, nil
}

func (u *UserRepo) Update(ctx context.Context, id uuid.UUID, data repoInterface.RepoUpdateMap) (*models.User, error) {
	// Unimplemented - No updatable user field yet
	dbUpdates := make(map[string]any)
	updatableFields := []string{"email_verified", "password_hash"}
	for _, k := range updatableFields {
		if v, ok := data[k]; ok {
			dbUpdates[k] = v
		}
	}
	db := u.base.GetDb(ctx)
	var updated models.User
	err := db.WithContext(ctx).Model(&models.User{}).Where("id = ?", id.String()).Updates(updatableFields).First(&updated).Error
	if err != nil {
		if errors.Is(gorm.ErrRecordNotFound, err) {
			return nil, repoInterface.ErrRecordNotFound
		}
		return nil, err
	}
	return &updated, nil
}

func (u *UserRepo) Delete(ctx context.Context, userID uuid.UUID) error {
	db := u.base.GetDb(ctx)
	err := db.WithContext(ctx).Where("id = ?", userID.String()).Delete(&models.User{}).Error
	if err != nil {
		if errors.Is(gorm.ErrRecordNotFound, err) {
			return repoInterface.ErrRecordNotFound
		}
		return err
	}
	return nil
}
