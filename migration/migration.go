package migration

import "userauth/src/models"


func Migration(){
	models.UserMigrate()
}