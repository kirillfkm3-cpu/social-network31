package models

type User struct { ID, Email, Password, FirstName, LastName, DateOfBirth, Avatar, Nickname, AboutMe string; IsPublic bool; CreatedAt string }
type RegisterRequest struct { Email, Password, FirstName, LastName, DateOfBirth, Avatar, Nickname, AboutMe string }
type LoginRequest struct { Email, Password string }