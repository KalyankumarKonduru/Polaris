package apiserver

import (
	"context"
	"fmt"
	"math"
	"math/rand/v2"
	"sync"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	pb "github.com/kalyankumarkonduru/polaris/gen/polaris/v1"
	"github.com/kalyankumarkonduru/polaris/internal/store"
)

// DemoServer implements PolarisServiceServer with in-memory policies for demo mode.
// No Kubernetes cluster required.
type DemoServer struct {
	pb.UnimplementedPolarisServiceServer
	mu         sync.RWMutex
	policies   map[string]*pb.ScalingPolicyProto
	eventStore store.EventStore
	rng        *rand.Rand
}

// NewDemoServer creates a gRPC server pre-loaded with demo policies.
func NewDemoServer(es store.EventStore) *DemoServer {
	s := &DemoServer{
		policies:   make(map[string]*pb.ScalingPolicyProto),
		eventStore: es,
		rng:        rand.New(rand.NewPCG(42, 0)),
	}
	s.seedPolicies()
	return s
}

func (s *DemoServer) seedPolicies() {
	policies := []*pb.ScalingPolicyProto{
		{
			Name: "web-frontend", Namespace: "production",
			TargetRef:   &pb.TargetRef{ApiVersion: "apps/v1", Kind: "Deployment", Name: "web-frontend"},
			MinReplicas: 3, MaxReplicas: 25,
			Signals: []*pb.SignalConfigProto{
				{Type: "prometheus", Query: "rate(http_requests_total[5m])", TargetValue: 50, Weight: 0.7},
				{Type: "prometheus", Query: "avg(container_cpu_usage_seconds)", TargetValue: 70, Weight: 0.3},
			},
			Prediction:       &pb.PredictionConfigProto{Enabled: true, LookbackDays: 14, HorizonMinutes: 15, SeasonLength: 24},
			CostOptimization: &pb.CostOptimizationConfigProto{PreferSpot: true, MaxSpotPercentage: 60},
			Policies:         &pb.ScalingPoliciesProto{CooldownSeconds: 300, MaxScaleUpPercent: 100, MaxScaleDownPercent: 50},
			Status:           &pb.ScalingStatusProto{CurrentReplicas: 8, DesiredReplicas: 8, LastScaleTime: timestamppb.Now(), PredictedLoad: 62.5, CostPerHour: "0.28"},
		},
		{
			Name: "api-gateway", Namespace: "production",
			TargetRef:   &pb.TargetRef{ApiVersion: "apps/v1", Kind: "Deployment", Name: "api-gateway"},
			MinReplicas: 2, MaxReplicas: 15,
			Signals: []*pb.SignalConfigProto{
				{Type: "prometheus", Query: "rate(grpc_requests_total[5m])", TargetValue: 100, Weight: 1.0},
			},
			Prediction:       &pb.PredictionConfigProto{Enabled: true, LookbackDays: 7, HorizonMinutes: 10, SeasonLength: 24},
			CostOptimization: &pb.CostOptimizationConfigProto{PreferSpot: false, MaxSpotPercentage: 30},
			Policies:         &pb.ScalingPoliciesProto{CooldownSeconds: 180, MaxScaleUpPercent: 50, MaxScaleDownPercent: 25},
			Status:           &pb.ScalingStatusProto{CurrentReplicas: 5, DesiredReplicas: 6, LastScaleTime: timestamppb.Now(), PredictedLoad: 78.2, CostPerHour: "0.18"},
		},
		{
			Name: "order-processor", Namespace: "production",
			TargetRef:   &pb.TargetRef{ApiVersion: "apps/v1", Kind: "Deployment", Name: "order-processor"},
			MinReplicas: 2, MaxReplicas: 20,
			Signals: []*pb.SignalConfigProto{
				{Type: "queue", Source: "kafka", Topic: "orders", ConsumerGroup: "order-processor-cg", TargetDepth: 100, Weight: 1.0},
			},
			CostOptimization: &pb.CostOptimizationConfigProto{PreferSpot: true, MaxSpotPercentage: 80},
			Policies:         &pb.ScalingPoliciesProto{CooldownSeconds: 60, MaxScaleUpPercent: 200, MaxScaleDownPercent: 50},
			Status:           &pb.ScalingStatusProto{CurrentReplicas: 4, DesiredReplicas: 4, LastScaleTime: timestamppb.Now(), CostPerHour: "0.14"},
		},
		{
			Name: "ml-inference", Namespace: "ml",
			TargetRef:   &pb.TargetRef{ApiVersion: "apps/v1", Kind: "Deployment", Name: "ml-inference"},
			MinReplicas: 1, MaxReplicas: 10,
			Signals: []*pb.SignalConfigProto{
				{Type: "http", Url: "http://ml-metrics:9090/gpu_util", JsonPath: "$.gpu_utilization", TargetValue: 80, Weight: 1.0},
			},
			Prediction:       &pb.PredictionConfigProto{Enabled: true, LookbackDays: 7, HorizonMinutes: 30, SeasonLength: 24},
			CostOptimization: &pb.CostOptimizationConfigProto{PreferSpot: false, MaxSpotPercentage: 0},
			Policies: &pb.ScalingPoliciesProto{CooldownSeconds: 600, MaxScaleUpPercent: 100, MaxScaleDownPercent: 25,
				Schedules: []*pb.SchedulePolicyProto{{Name: "business-hours", Cron: "0 8 * * 1-5", Duration: "12h", MinReplicas: 3, MaxReplicas: 10}},
			},
			Status: &pb.ScalingStatusProto{CurrentReplicas: 3, DesiredReplicas: 3, LastScaleTime: timestamppb.Now(), PredictedLoad: 55.0, CostPerHour: "0.42"},
		},
		{
			Name: "demo-app", Namespace: "default",
			TargetRef:   &pb.TargetRef{ApiVersion: "apps/v1", Kind: "Deployment", Name: "demo-app"},
			MinReplicas: 2, MaxReplicas: 20,
			Signals: []*pb.SignalConfigProto{
				{Type: "prometheus", Query: "rate(http_requests_total{app=\"demo\"}[5m])", TargetValue: 50, Weight: 1.0},
			},
			Prediction:       &pb.PredictionConfigProto{Enabled: true, LookbackDays: 14, HorizonMinutes: 15, SeasonLength: 24},
			CostOptimization: &pb.CostOptimizationConfigProto{PreferSpot: true, MaxSpotPercentage: 50},
			Policies:         &pb.ScalingPoliciesProto{CooldownSeconds: 300, MaxScaleUpPercent: 100, MaxScaleDownPercent: 50},
			Status:           &pb.ScalingStatusProto{CurrentReplicas: 2, DesiredReplicas: 2, LastScaleTime: timestamppb.Now(), CostPerHour: "0.07"},
		},
	}

	for _, p := range policies {
		p.Status.ActiveSignals = s.generateSignals(p)
		s.policies[p.Namespace+"/"+p.Name] = p
	}
}

func (s *DemoServer) generateSignals(p *pb.ScalingPolicyProto) []*pb.SignalStatusProto {
	hour := float64(time.Now().Hour()) + float64(time.Now().Minute())/60.0
	cpuBase := 30.0 + 40.0*math.Sin((hour-6)*math.Pi/12.0)
	var signals []*pb.SignalStatusProto
	for _, sig := range p.Signals {
		name := sig.Query
		if name == "" {
			name = sig.Topic
		}
		if name == "" {
			name = sig.Url
		}
		signals = append(signals, &pb.SignalStatusProto{
			Type:         sig.Type,
			Name:         name,
			CurrentValue: math.Round(cpuBase*10) / 10,
			Healthy:      true,
		})
	}
	return signals
}

func (s *DemoServer) key(namespace, name string) string {
	return namespace + "/" + name
}

func (s *DemoServer) CreateScalingPolicy(_ context.Context, req *pb.CreateScalingPolicyRequest) (*pb.ScalingPolicyProto, error) {
	if req.Policy == nil {
		return nil, status.Error(codes.InvalidArgument, "policy is required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	p := req.Policy
	if p.Status == nil {
		p.Status = &pb.ScalingStatusProto{CurrentReplicas: p.MinReplicas, DesiredReplicas: p.MinReplicas}
	}
	s.policies[s.key(p.Namespace, p.Name)] = p
	return p, nil
}

func (s *DemoServer) GetScalingPolicy(_ context.Context, req *pb.GetScalingPolicyRequest) (*pb.ScalingPolicyProto, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	p, ok := s.policies[s.key(req.Namespace, req.Name)]
	if !ok {
		return nil, status.Errorf(codes.NotFound, "policy %s/%s not found", req.Namespace, req.Name)
	}
	return p, nil
}

func (s *DemoServer) ListScalingPolicies(_ context.Context, req *pb.ListScalingPoliciesRequest) (*pb.ListScalingPoliciesResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var policies []*pb.ScalingPolicyProto
	for _, p := range s.policies {
		if req.Namespace == "" || p.Namespace == req.Namespace {
			policies = append(policies, p)
		}
	}
	return &pb.ListScalingPoliciesResponse{Policies: policies}, nil
}

func (s *DemoServer) UpdateScalingPolicy(_ context.Context, req *pb.UpdateScalingPolicyRequest) (*pb.ScalingPolicyProto, error) {
	if req.Policy == nil {
		return nil, status.Error(codes.InvalidArgument, "policy is required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	key := s.key(req.Policy.Namespace, req.Policy.Name)
	if _, ok := s.policies[key]; !ok {
		return nil, status.Errorf(codes.NotFound, "policy %s not found", key)
	}
	s.policies[key] = req.Policy
	return req.Policy, nil
}

func (s *DemoServer) DeleteScalingPolicy(_ context.Context, req *pb.DeleteScalingPolicyRequest) (*emptypb.Empty, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	key := s.key(req.Namespace, req.Name)
	if _, ok := s.policies[key]; !ok {
		return nil, status.Errorf(codes.NotFound, "policy %s not found", key)
	}
	delete(s.policies, key)
	return &emptypb.Empty{}, nil
}

func (s *DemoServer) GetScalingState(_ context.Context, req *pb.GetScalingStateRequest) (*pb.ScalingState, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	p, ok := s.policies[s.key(req.Namespace, req.Name)]
	if !ok {
		return nil, status.Errorf(codes.NotFound, "policy %s/%s not found", req.Namespace, req.Name)
	}

	state := &pb.ScalingState{
		CurrentReplicas: p.Status.CurrentReplicas,
		DesiredReplicas: p.Status.DesiredReplicas,
		LastScaleTime:   p.Status.LastScaleTime,
		PredictedLoad:   p.Status.PredictedLoad,
		CostPerHour:     p.Status.CostPerHour,
		ActiveSignals:   s.generateSignals(p),
	}
	return state, nil
}

func (s *DemoServer) GetScalingHistory(ctx context.Context, req *pb.GetScalingHistoryRequest) (*pb.ScalingHistoryResponse, error) {
	if s.eventStore == nil {
		return &pb.ScalingHistoryResponse{}, nil
	}

	from := time.Now().Add(-24 * time.Hour)
	to := time.Now().Add(24 * time.Hour) // include future-dated simulated events
	limit := 100

	if req.From != nil {
		from = req.From.AsTime()
	}
	if req.To != nil {
		to = req.To.AsTime()
	}
	if req.Limit > 0 {
		limit = int(req.Limit)
	}

	events, err := s.eventStore.ListEvents(ctx, req.Name, req.Namespace, from, to, limit)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "listing events: %v", err)
	}

	pbEvents := make([]*pb.ScalingEvent, 0, len(events))
	for _, e := range events {
		pbe := &pb.ScalingEvent{
			Id:              e.ID,
			PolicyName:      e.PolicyName,
			PolicyNamespace: e.PolicyNamespace,
			Timestamp:       timestamppb.New(e.Timestamp),
			FromReplicas:    e.FromReplicas,
			ToReplicas:      e.ToReplicas,
			Reason:          e.Reason,
			SignalValues:    e.SignalValues,
		}
		if e.PredictedLoad != nil {
			pbe.PredictedLoad = *e.PredictedLoad
		}
		if e.CostPerHour != nil {
			pbe.CostPerHour = *e.CostPerHour
		}
		pbEvents = append(pbEvents, pbe)
	}
	return &pb.ScalingHistoryResponse{Events: pbEvents}, nil
}

func (s *DemoServer) TriggerOverride(_ context.Context, req *pb.TriggerOverrideRequest) (*pb.OverrideResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	key := s.key(req.Namespace, req.Name)
	p, ok := s.policies[key]
	if !ok {
		return nil, status.Errorf(codes.NotFound, "policy %s not found", key)
	}

	if req.Replicas < 0 {
		return &pb.OverrideResponse{Accepted: false, Message: "replicas must be non-negative"}, nil
	}

	p.Status.DesiredReplicas = req.Replicas
	p.Status.CurrentReplicas = req.Replicas
	p.Status.LastScaleTime = timestamppb.Now()

	return &pb.OverrideResponse{
		Accepted: true,
		Message:  fmt.Sprintf("Override applied: %d replicas for %s", req.Replicas, req.Duration),
	}, nil
}

func (s *DemoServer) AlertmanagerWebhook(_ context.Context, req *pb.AlertmanagerPayload) (*pb.WebhookResponse, error) {
	processed := 0
	for _, alert := range req.Alerts {
		if alert.Status == "firing" {
			processed++
		}
	}
	return &pb.WebhookResponse{
		Processed: true,
		Message:   fmt.Sprintf("Processed %d alerts", processed),
	}, nil
}

// UpdatePolicyState is called by the simulator to update policy state.
func (s *DemoServer) UpdatePolicyState(namespace, name string, currentReplicas, desiredReplicas int32, costPerHour float64) {
	s.mu.Lock()
	defer s.mu.Unlock()

	key := s.key(namespace, name)
	p, ok := s.policies[key]
	if !ok {
		return
	}
	p.Status.CurrentReplicas = currentReplicas
	p.Status.DesiredReplicas = desiredReplicas
	p.Status.LastScaleTime = timestamppb.Now()
	p.Status.CostPerHour = fmt.Sprintf("%.2f", costPerHour)
	p.Status.ActiveSignals = s.generateSignals(p)
}
