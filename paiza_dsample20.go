package main
import "fmt"
import "os"
import "bufio"
import "strconv"
import "strings"

func main(){
    // 自分の得意な言語で
    // Let's チャレンジ！！
    sc := bufio.NewScanner(os.Stdin)
    sc.Scan()
    
    n , _ := strconv.Atoi(sc.Text())
    
    sc.Scan()
    data := sc.Text()
    array1 := strings.Split(data,"")
    score := 0
    
    for i := 0 ; i < n ; i++ {
        d := array1[i]
        if d == "o" {
            score += 10
        }
    }
    fmt.Println(score)
}