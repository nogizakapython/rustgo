package main
import "fmt"
import "bufio"
import "os"
import "strconv"

func main(){
    // 自分の得意な言語で
    // Let's チャレンジ！！
    sc := bufio.NewScanner(os.Stdin)
    sc.Scan()
    a , _ := strconv.Atoi(sc.Text())
    
    sc.Scan()
    m , _ := strconv.Atoi(sc.Text())
    
    ans := a * 7 - m 
    
    if ans < 0 {
        fmt.Println(0)
    } else {
        fmt.Println(ans)    
    }
    
    
}