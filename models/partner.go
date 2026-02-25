package models

type Partner struct {
    Initials    string
    Name        string
    Email       string
    ID          string
    Role        string
    Status      string
    StatusClass string // for CSS class
    Location    string
    JoinDate    string
}
