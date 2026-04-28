package models

type Post struct { ID, UserID, Content, Image, Privacy, CreatedAt string; Comments []Comment }
type Comment struct { ID, PostID, GroupID, UserID, Content, Image, CreatedAt string }