package models

type Group struct { ID, Title, Description, CreatorID, CreatedAt string; Members []User }
type Event struct { ID, GroupID, Title, Description, EventTime, CreatedAt string }