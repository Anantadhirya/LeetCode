type Cashier struct {
    m map[int]int
    discount int
    cnt, n int
}


func Constructor(n int, discount int, products []int, prices []int) Cashier {
    c := Cashier{}
    c.discount = discount
    c.n = n
    c.m = make(map[int]int, len(products))
    for i := range products {
        c.m[products[i]] = prices[i]
    }
    return c
}


func (this *Cashier) GetBill(product []int, amount []int) float64 {
    bill := float64(0)
    for i := range product {
        bill += float64(this.m[product[i]]) * float64(amount[i])
    }
    this.cnt++
    if this.cnt % this.n == 0 { bill = bill * (float64(100 - this.discount) / 100) }
    return bill
}


/**
 * Your Cashier object will be instantiated and called as such:
 * obj := Constructor(n, discount, products, prices);
 * param_1 := obj.GetBill(product,amount);
 */