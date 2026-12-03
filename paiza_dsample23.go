package main
import "fmt"
import "strconv"
import "os"
import "bufio"


func main(){
    // 自分の得意な言語で
    // Let's チャレンジ！！
    sc := bufio.NewScanner(os.Stdin)
    sc.Scan()
    
    n, _ := strconv.Atoi(sc.Text())
    n -= 1
    sc.Scan()
    
    a := sc.Text()
    
    sc.Scan()
    
    b :=sc.Text()
    
    if a > b {
        fmt.Println("Yes")
    } else {
        fmt.Println("No")
    }
    
    //fmt.Println("XXXXXX")
}