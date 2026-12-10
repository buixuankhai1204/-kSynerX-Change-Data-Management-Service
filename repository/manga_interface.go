package repository

import "github.com/buixuankhai1204/-kSynerX-Change-Data-Management-Service/model"

type MangaRepositoryInterface interface {
	InsertManga(model.PostManga) bool
	GetAllManga() []model.Manga
	GetOneManga(uint) model.Manga
	UpdateManga(uint, model.PostManga) model.Manga
	DeleteManga(uint) bool
}
