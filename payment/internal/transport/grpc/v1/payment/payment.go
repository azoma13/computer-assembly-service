package payment
import ( 
	"google.golang.org/grpc"
	
	"github.com/azoma13/computer-assembly-service/payment/internal/usecase"
	"github.com/azoma13/computer-assembly-service/payment/internal/usecase/payment"
	paymentV1 "github.com/azoma13/computer-assembly-service/shared/pkg/proto/payment"
)

type serverAPI struct {
	paymentV1.UnimplementedPaymentsServer

	paymentUC *payment.PaymentUseCase
}

func RegisterPayment(gRPC *grpc.Server, uc *usecase.UseCase) {
	paymentV1.RegisterPaymentsServer(gRPC, &serverAPI{paymentUC: uc.Payment})
}
