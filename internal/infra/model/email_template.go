package model

import (
	"github.com/flametest/courier/internal/constant/enum"
	"github.com/flametest/vita/vgorm"
)

// EmailTemplate holds Go-template sources for the subject and the HTML/text
// body. Status gates sending: only active templates can be used, and both
// save and activate compile-check the sources first.
type EmailTemplate struct {
	vgorm.BasePostgres
	Name            string              `gorm:"column:name;type:varchar(255);not null"`
	Description     string              `gorm:"column:description;type:varchar(512)"`
	AppCode         string              `gorm:"column:app_code;type:varchar(32);not null;default:'default'"`
	SubjectTemplate string              `gorm:"column:subject_template;type:text;not null"`
	ContentTemplate string              `gorm:"column:content_template;type:text;not null"`
	TemplateType    enum.TemplateType   `gorm:"column:template_type;type:varchar(32);not null;default:'external'"`
	Status          enum.TemplateStatus `gorm:"column:status;type:varchar(32);not null;default:'draft'"`
	Note            string              `gorm:"column:note;type:text"`
}

func (EmailTemplate) TableName() string { return "email_template" }
