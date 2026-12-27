package model

import (
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/xujintao/balgass/src/server-game/conf"
	"github.com/xujintao/balgass/src/server-game/game/item"
	"github.com/xujintao/balgass/src/server-game/game/skill"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

const (
	MaxAccountsPerUser = 5
)

var (
	ErrAccountLimitReached = errors.New("account limit reached")
	ErrAccountForbidden    = errors.New("account does not belong to user")
	ErrInvalidAccountInput = errors.New("invalid account input")
)

func init() {
	DB.init()
}

var DB db

type db struct {
	*gorm.DB
}

func (db *db) init() {
	// connect postgress
	slog.Info("gorm connect postgress", "host", conf.Server.DBHost, "name", conf.Server.DBName)
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable",
		conf.Server.DBUser,
		conf.Server.DBPassword,
		conf.Server.DBHost,
		conf.Server.DBPort,
		conf.Server.DBName,
	)
	gdb, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		slog.Error("gorm.Open", "err", err)
		os.Exit(1)
	}

	// auto migrate
	slog.Info("auto migrate")
	if err := gdb.AutoMigrate(
		&Account{},
		&Character{},
	); err != nil {
		slog.Error("gdb.AutoMigrate", "err", err)
		os.Exit(1)
	}
	if conf.Server.Debug {
		db.DB = gdb.Debug()
	} else {
		db.DB = gdb
	}
}

type Account struct {
	ID                 int            `json:"id,omitempty" gorm:"primarykey"`
	Name               string         `json:"name" validate:"omitempty,max=10,min=1,ascii" gorm:"unique"`
	Password           string         `json:"password,omitempty" validate:"omitempty,max=10"`
	Characters         []*Character   `json:"characters" validate:"-"`
	UserEmail          string         `json:"user_email" validate:"required" gorm:"index"`
	Warehouse          item.Warehouse `json:"warehouse,omitempty" validate:"-" gorm:"type:jsonb"`
	WarehouseExpansion int            `json:"warehouse_expansion,omitempty" validate:"-"`
	WarehouseMoney     int            `json:"warehouse_money,omitempty" validate:"-"`
	CreatedAt          time.Time      `json:"-"`
	UpdatedAt          time.Time      `json:"-"`
}

func generateAccountName() (string, error) {
	const alphabet = "0123456789abcdefghijklmnopqrstuvwxyz"
	var raw [9]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	var out [10]byte
	out[0] = 'u'
	for i, b := range raw {
		out[i+1] = alphabet[int(b)%len(alphabet)]
	}
	return string(out[:]), nil
}

func isValidASCIIAccountName(name string) bool {
	if len(name) < 1 || len(name) > 10 {
		return false
	}
	for i := 0; i < len(name); i++ {
		if name[i] < 0x21 || name[i] > 0x7e {
			return false
		}
	}
	return true
}

// https://stackoverflow.com/questions/66135691/automatically-delete-not-null-constraints-on-unused-columns-after-migration
func (db *db) CreateAccount(p *Account) error {
	if p == nil {
		return ErrInvalidAccountInput
	}
	p.UserEmail = strings.TrimSpace(p.UserEmail)
	if p.UserEmail == "" {
		return ErrInvalidAccountInput
	}
	p.Name = strings.TrimSpace(p.Name)
	passwordless := p.Name == ""
	if passwordless {
		p.Password = ""
	} else if !isValidASCIIAccountName(p.Name) || len(p.Password) > 10 {
		return ErrInvalidAccountInput
	}

	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtext(?))", p.UserEmail).Error; err != nil {
			return err
		}
		var count int64
		if err := tx.Model(&Account{}).Where("user_email = ?", p.UserEmail).Count(&count).Error; err != nil {
			return err
		}
		if count >= MaxAccountsPerUser {
			return ErrAccountLimitReached
		}
		if !passwordless {
			result := tx.FirstOrCreate(p, &Account{Name: p.Name})
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected != 1 {
				return gorm.ErrDuplicatedKey
			}
			return nil
		}
		for i := 0; i < 8; i++ {
			name, err := generateAccountName()
			if err != nil {
				return err
			}
			candidate := &Account{
				Name:      name,
				Password:  "",
				UserEmail: p.UserEmail,
			}
			result := tx.FirstOrCreate(candidate, &Account{Name: name})
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 1 {
				*p = *candidate
				return nil
			}
		}
		return gorm.ErrDuplicatedKey
	})
	if err != nil {
		return err
	}
	p.Password = ""
	return nil
}

func (db *db) UpdateAccountWarehouse(a *Account) error {
	return db.Model(a).
		Select("Warehouse", "WarehouseMoney").
		Updates(a).Error
}

func (db *db) GetAccountByName(name string) (*Account, error) {
	p := Account{}
	err := db.Where(&Account{
		Name: name,
	}).First(&p).Error
	return &p, err
}

func (db *db) GetAccountByID(id int) (*Account, error) {
	p := Account{ID: id}
	err := db.First(&p).Error
	return &p, err
}

func (db *db) GetAccountList(email string) ([]*Account, error) {
	var accs []*Account
	var err error
	query := db.Preload("Characters", func(tx *gorm.DB) *gorm.DB {
		return tx.Order("position ASC")
	}).Order("id ASC").Omit("Password")
	if email == "" {
		err = query.
			Find(&accs).
			Error
	} else {
		err = query.Where("user_email = ?", email).
			Find(&accs).
			Error
	}
	if err != nil {
		return nil, err
	}
	return accs, nil
}

func (db *db) DeleteAccount(id int) error {
	return db.Delete(&Account{ID: id}).Error
}

type Character struct {
	ID                 int            `json:"id" gorm:"primarykey"`
	AccountID          int            `json:"-" validate:"-" gorm:"not null"`
	Position           int            `json:"position" validate:"-" gorm:"not null"`
	Name               string         `json:"name" validate:"required,max=10,min=1,ascii" gorm:"unique"`
	Class              int            `json:"class"`
	ChangeUp           int            `json:"change_up"`
	MapNumber          int            `json:"map_number"`
	X                  int            `json:"x,omitempty"`
	Y                  int            `json:"y,omitempty"`
	Dir                int            `json:"dir,omitempty"`
	Money              int            `json:"money,omitempty"`
	Strength           int            `json:"strength,omitempty"`
	Dexterity          int            `json:"dexterity,omitempty"`
	Vitality           int            `json:"vitality,omitempty"`
	Energy             int            `json:"energy,omitempty"`
	Leadership         int            `json:"leadership,omitempty"`
	Level              int            `json:"level"`
	LevelPoint         int            `json:"level_point,omitempty"`
	Experience         int            `json:"experience,omitempty"`
	MasterLevel        int            `json:"master_level"`
	MasterPoint        int            `json:"master_point,omitempty"`
	MasterExperience   int            `json:"master_experience,omitempty"`
	HP                 int            `json:"hp,omitempty"`
	MP                 int            `json:"mp,omitempty"`
	LevelHP            float32        `json:"level_hp,omitempty" gorm:"-"`
	LevelMP            float32        `json:"level_mp,omitempty" gorm:"-"`
	VitalityHP         float32        `json:"vitality_hp,omitempty" gorm:"-"`
	EnergyMP           float32        `json:"energy_mp,omitempty" gorm:"-"`
	InventoryExpansion int            `json:"inventory_expansion,omitempty"`
	Inventory          item.Inventory `json:"inventory,omitempty" validate:"-" gorm:"type:jsonb;default:'[]'"`
	Skills             skill.Skills   `json:"skills,omitempty" validate:"-" gorm:"type:jsonb;default:'[]'"`
	MuKey              MsgMuKey       `json:"mu_key,omitempty" validate:"-" gorm:"type:jsonb;default:'{}'"`
	MuBot              MsgMuBot       `json:"mu_bot,omitempty" validate:"-" gorm:"type:jsonb;default:'{}'"`
	CreatedAt          time.Time      `json:"-"`
	UpdatedAt          time.Time      `json:"-"`
}

func (db *db) CreateCharacter(c *Character) error {
	result := db.FirstOrCreate(c, &Character{Name: c.Name})
	if result.RowsAffected != 1 {
		return gorm.ErrDuplicatedKey
	}
	return nil
}

func (db *db) UpdateCharacter(c *Character) error {
	return db.Model(c).
		Select("*").Omit(
		"ID",
		"AccountID",
		"Position",
		"Name",
		"Class",
		"MuKey",
		"MuBot",
		"CreatedAt").
		Updates(c).Error
}

func (db *db) UpdateCharacterMuKey(id int, key *MsgDefineMuKey) error {
	return db.Model(&Character{ID: id}).Update("MuKey", key).Error
}

func (db *db) UpdateCharacterMuBot(id int, bot *MsgDefineMuBot) error {
	return db.Model(&Character{ID: id}).Update("MuBot", bot).Error
}

func (db *db) GetCharacterList(aid int) ([]*Character, error) {
	var chars []*Character
	err := db.Order("position ASC").
		Where("account_id = ?", aid).
		Where("position >= ? AND position < ?", 0, 5).
		Find(&chars).Error
	return chars, err
}

func (db *db) GetCharacterByName(aid int, name string) (*Character, error) {
	c := Character{}
	err := db.First(&c, &Character{
		AccountID: aid,
		Name:      name,
	}).Error
	return &c, err
}

func (db *db) DeleteCharacterByName(aid int, name string) error {
	result := db.Delete(&Character{}, &Character{
		AccountID: aid,
		Name:      name,
	})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
