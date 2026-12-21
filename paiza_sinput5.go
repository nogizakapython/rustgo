package main
import "fmt"
import "os"
import "bufio"
func main(){
    // 自分の得意な言語で
    // Let's チャレンジ！！
    sc := bufio.NewScanner(os.Stdin)
    n := 1000 
    for i := 0; i < n ; i++ {
        sc.Scan()
        s := sc.Text()
        fmt.Println(s)    
    }
    
}