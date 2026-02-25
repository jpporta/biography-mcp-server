package user

import "embed"

var Data embed.FS

type User struct {
	PersonalInfo
}

func GetUser() User {
	personalInfo := personalInfo()
	return User{
		PersonalInfo: personalInfo,
	}
}
