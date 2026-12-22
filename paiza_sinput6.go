package main
import "fmt"
import "strings"
func main(){
    // 自分の得意な言語で
    // Let's チャレンジ！！
    s := "Hello paiza"
    array1 := strings.Split(s," ")
    n := len(array1)
    for i := 0;i < n ; i ++{
        fmt.Println(array1[i])
    }
    //fmt.Println(s)
}