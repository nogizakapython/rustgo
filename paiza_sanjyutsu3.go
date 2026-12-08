package main
import "fmt"
import "os"
import "bufio"

import "strconv"


func main(){
    // 自分の得意な言語で
    // Let's チャレンジ！！
    sc := bufio.NewScanner(os.Stdin)
    sc.Scan()
    
    
    x  := 437326
    y  := 9085
    ans1 := x / y
    ans2 := x % y
    fmt.Println(strconv.Itoa(ans1) + " " + strconv.Itoa(ans2))
}