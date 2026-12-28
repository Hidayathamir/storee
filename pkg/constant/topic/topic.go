package topic

type Topic struct {
	Primary string
}

func (t Topic) Retry() string {
	return t.Primary + ".retry"
}

func (t Topic) DLQ() string {
	return t.Primary + ".dlq"
}

var (
	EmailVerification = Topic{Primary: "email.verification"}
	OrderStatus       = Topic{Primary: "order.status"}
	ProductChanged    = Topic{Primary: "product.changed"}
)
