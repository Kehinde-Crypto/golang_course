package main

import "fmt"

func main() {
	fmt.Println("welcome to golang")
	  kehinde := User{"browns", "kehinde@dev.com", true , 19}
		fmt.Println(kehinde)
		fmt.Printf("kehinde details include + %v\n" , kehinde)
		kehinde.GetStatus()
		kehinde.UserMail()
		fmt.Println("my name is %s , \n", kehinde.name , kehinde.Email)
		// fmt.Println("my name is %v and email is %s\n" , kehinde.name )
}
type User struct{
	name  string
	Email  string
	Status  bool
	age    int
	
}
// to import it
func (u User) GetStatus(){
	fmt.Println("is the user active", u.Status)
}

func (u User) UserMail(){
	 u.Email = "test@gmail.dev"
   fmt.Println("email of this user is ", u.Email)

	}