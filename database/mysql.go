package database

var connection string

// function yang otomatis dieksekusi
func init()  {
	connection = "MySQL"
}

func GetDatabase() string {
	return connection
}