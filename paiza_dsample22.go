package main
import "fmt"
import "os"
import "strconv"
import "bufio"
import "strings"

func main(){
    // 自分の得意な言語で
    // Let's チャレンジ！！
    
    sc := bufio.NewScanner(os.Stdin)
    
    sc.Scan()
    
    data := sc.Text()
    array1 := strings.Split(data," ")
    
    a,_ := strconv.ParseInt(array1[0],10,64)
    b,_ := strconv.ParseInt(array1[1],10,64)
    c,_ := strconv.ParseInt(array1[2],10,64)
    
    if a > c/b {
        fmt.Println("Yes")
    } else {
        fmt.Println("No")
    }
    
    
    //fmt.Println("XXXXXX")
}