package main
import "fmt"
import "os"
import "bufio"
import "strings"
import "strconv"


func main(){
    // 自分の得意な言語で
    // Let's チャレンジ！！
    
    sc := bufio.NewScanner(os.Stdin)
    
    sc.Scan()
    
    d := sc.Text()
    data := strings.Split(d,"")
    
    a,_ := strconv.Atoi(data[0])
    b := data[1]
    c,_ := strconv.Atoi(data[2])
    
    ans := 0
    
    if b == "+" {
        ans = a + c
    }
    
    if b == "-" {
        ans = a - c
    }
    if (b == "x") {
        ans = a * c
    }
    
    
    fmt.Println(ans)
}