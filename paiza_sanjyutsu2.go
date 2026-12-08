package main
import "fmt"
import "strings"
import "os"
import "bufio"
import "strconv"


func main(){
    // 自分の得意な言語で
    // Let's チャレンジ！！
    
    sc := bufio.NewScanner(os.Stdin)
    sc.Scan()
    data := sc.Text()
    array1 := strings.Split(data," ")
    a , _ := strconv.Atoi(array1[0])
    b , _ := strconv.Atoi(array1[1])
    ans1 := a - b 
    ans2 := a * b
    fmt.Println(strconv.Itoa(ans1) + " " + strconv.Itoa(ans2))
}