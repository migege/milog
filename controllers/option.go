package controllers

import (
	"fmt"

	"github.com/migege/milog/models"
)

type OptionController struct {
	AdminController
}

func (this *OptionController) setOptionsData(names *[]string) {
	options_map := models.NewOptionModel().Names(names)
	var options []*models.Option
	for _, option := range options_map {
		options = append(options, option)
	}
	this.Data["Options"] = options
}

func (this *OptionController) Basic() {
	this.TplName = "option.tpl"
	this.Data["PageTitle"] = fmt.Sprintf("Basic Options - Admin - %s", this.blogTitle)

	names := []string{
		models.OPTION_BLOG_TITLE,
		models.OPTION_BLOG_DESC,
		models.OPTION_BLOG_URL,
		models.OPTION_COMMENT_DEFAULT_STATUS,
		models.OPTION_POSTS_PER_PAGE,
	}
	this.setOptionsData(&names)
}

func (this *OptionController) DoEdit() {
	input, err := this.Input()
	if err != nil {
		panic(err)
	}
	err = models.NewOptionModel().Save(input)
	if err != nil {
		panic(err)
	}

	this.Redirect("/admin/options", 302)
}
