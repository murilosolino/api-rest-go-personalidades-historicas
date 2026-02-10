package controllers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/murilosolino/api-rest-go/backend/app/helper"
	"github.com/murilosolino/api-rest-go/backend/app/models"
	"github.com/murilosolino/api-rest-go/backend/config/database"
	"gorm.io/gorm"
)

func Home(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "HOME PAGE")
}

func TodasPersonalidades(w http.ResponseWriter, r *http.Request) {
	var p []models.Personalidade
	database.DB.Find(&p)
	data := map[string]interface{}{
		"personalidades": p,
	}
	helper.OkResponse(w, &data)
}

func BuscarPersonalidadePorId(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		panic(err.Error())
	}
	p := models.Personalidade{}
	result := database.DB.First(&p, id)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			helper.NotFoundRecordResponse(w)
			return
		}

		helper.GenericErrorResponse(w, result.Error)
		return
	}

	data := map[string]interface{}{
		"personalidade": p,
	}
	helper.OkResponse(w, &data)
}

func CriaUmaNovaPersonalidade(w http.ResponseWriter, r *http.Request) {
	personalidade := models.Personalidade{}
	err := json.NewDecoder(r.Body).Decode(&personalidade)
	if err != nil {
		helper.GenericErrorResponse(w, err)
		return
	}

	database.DB.Create(&personalidade)

	helper.CreatedRecordResponse(w)
}

func DeletePersonalidade(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		panic(err.Error())
	}

	personalidade := models.Personalidade{}
	result := database.DB.First(&personalidade, id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			helper.NotFoundRecordResponse(w)
			return
		}
		helper.GenericErrorResponse(w, result.Error)
		return
	}

	result = database.DB.Delete(&personalidade)
	if result.Error != nil {
		helper.GenericErrorResponse(w, result.Error)
		return
	}

	helper.NoContentResponse(w)
}

func EditaPersonalidade(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		panic(err.Error())
	}

	personalidade := models.Personalidade{}
	result := database.DB.First(&personalidade, id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			helper.NotFoundRecordResponse(w)
			return
		}
		helper.GenericErrorResponse(w, result.Error)
		return
	}

	json.NewDecoder(r.Body).Decode(&personalidade)
	result = database.DB.Save(&personalidade)
	if result.Error != nil {
		helper.GenericErrorResponse(w, result.Error)
		return
	}
	helper.NoContentResponse(w)
}
