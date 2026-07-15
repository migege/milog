package models

import (
	"errors"

	"golang.org/x/crypto/bcrypt"
)

const (
	TABLE_NAME_AUTHOR = "t_authors"
)

var (
	ErrWrongUserOrPass = errors.New("error: wrong username or password")
)

const dummyPasswordHash = "$2a$10$7EqJtq98hPqEX7fNZaFWoO5uV84ma1d1tJbU5XhY6Bq0Q8bQ9yD1W"

type Author struct {
	AuthorId             int    `orm:"auto"`
	AuthorName           string `orm:"unique;size(128)"`
	AuthorPassword       string `orm:"size(128)"`
	AuthorMail           string `orm:"unique;size(128)"`
	AuthorUrl            string `orm:"size(128)"`
	AuthorRegisteredTime string `orm:"auto_now_add;type(datetime)"`
	AuthorStatus         int
	DisplayName          string  `orm:"unique;size(128)"`
	Posts                []*Post `orm:"reverse(many)"`
}

func (this *Author) TableName() string {
	return TABLE_NAME_AUTHOR
}

type AuthorModel struct {
}

func NewAuthorModel() *AuthorModel {
	return new(AuthorModel)
}

func (this *AuthorModel) ById(id int) (*Author, error) {
	o := ORM()
	author := &Author{AuthorId: id}
	err := o.Read(author)
	return author, err
}

func (this *AuthorModel) ByName(name string) (*Author, error) {
	author := &Author{AuthorName: name}
	o := ORM()
	err := o.QueryTable(TABLE_NAME_AUTHOR).Filter("AuthorName", name).One(author)
	return author, err
}

func (this *AuthorModel) Validate(name, password string) error {
	author := &Author{}
	hash := dummyPasswordHash
	if err := ORM().QueryTable(TABLE_NAME_AUTHOR).Filter("AuthorName", name).One(author); err == nil {
		hash = author.AuthorPassword
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil && author.AuthorName == name {
		return nil
	}
	return ErrWrongUserOrPass
}
