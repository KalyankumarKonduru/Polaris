package apiserver

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	autoscalingv1alpha1 "github.com/kalyankumarkonduru/polaris/api/v1alpha1"
	pb "github.com/kalyankumarkonduru/polaris/gen/polaris/v1"
	"github.com/kalyankumarkonduru/polaris/internal/store"
)

// Server implements the PolarisService gRPC server.
type Server struct {
	pb.UnimplementedPolarisServiceServer
	client     client.Client
	eventStore store.EventStore
}

// NewServer creates a new gRPC API server.
func NewServer(c client.Client, es store.EventStore) *Server {
	return &Server{
		client:     c,
		eventStore: es,
	}
}

func (s *Server) CreateScalingPolicy(ctx context.Context, req *pb.CreateScalingPolicyRequest) (*pb.ScalingPolicyProto, error) {
	if req.Policy == nil {
		return nil, status.Error(codes.InvalidArgument, "policy is required")
	}

	sp := protoToScalingPolicy(req.Policy)
	if err := s.client.Create(ctx, &sp); err != nil {
		return nil, status.Errorf(codes.Internal, "creating scaling policy: %v", err)
	}

	return scalingPolicyToProto(&sp), nil
}

func (s *Server) GetScalingPolicy(ctx context.Context, req *pb.GetScalingPolicyRequest) (*pb.ScalingPolicyProto, error) {
	var sp autoscalingv1alpha1.ScalingPolicy
	key := types.NamespacedName{Name: req.Name, Namespace: req.Namespace}
	if err := s.client.Get(ctx, key, &sp); err != nil {
		return nil, status.Errorf(codes.NotFound, "scaling policy %s/%s not found: %v", req.Namespace, req.Name, err)
	}
	return scalingPolicyToProto(&sp), nil
}

func (s *Server) ListScalingPolicies(ctx context.Context, req *pb.ListScalingPoliciesRequest) (*pb.ListScalingPoliciesResponse, error) {
	var list autoscalingv1alpha1.ScalingPolicyList
	opts := []client.ListOption{}
	if req.Namespace != "" {
		opts = append(opts, client.InNamespace(req.Namespace))
	}
	if err := s.client.List(ctx, &list, opts...); err != nil {
		return nil, status.Errorf(codes.Internal, "listing scaling policies: %v", err)
	}

	policies := make([]*pb.ScalingPolicyProto, 0, len(list.Items))
	for i := range list.Items {
		policies = append(policies, scalingPolicyToProto(&list.Items[i]))
	}
	return &pb.ListScalingPoliciesResponse{Policies: policies}, nil
}

func (s *Server) UpdateScalingPolicy(ctx context.Context, req *pb.UpdateScalingPolicyRequest) (*pb.ScalingPolicyProto, error) {
	if req.Policy == nil {
		return nil, status.Error(codes.InvalidArgument, "policy is required")
	}

	var existing autoscalingv1alpha1.ScalingPolicy
	key := types.NamespacedName{Name: req.Policy.Name, Namespace: req.Policy.Namespace}
	if err := s.client.Get(ctx, key, &existing); err != nil {
		return nil, status.Errorf(codes.NotFound, "scaling policy %s/%s not found: %v", key.Namespace, key.Name, err)
	}

	updated := protoToScalingPolicy(req.Policy)
	existing.Spec = updated.Spec
	if err := s.client.Update(ctx, &existing); err != nil {
		return nil, status.Errorf(codes.Internal, "updating scaling policy: %v", err)
	}

	return scalingPolicyToProto(&existing), nil
}

func (s *Server) DeleteScalingPolicy(ctx context.Context, req *pb.DeleteScalingPolicyRequest) (*emptypb.Empty, error) {
	var sp autoscalingv1alpha1.ScalingPolicy
	key := types.NamespacedName{Name: req.Name, Namespace: req.Namespace}
	if err := s.client.Get(ctx, key, &sp); err != nil {
		return nil, status.Errorf(codes.NotFound, "scaling policy %s/%s not found: %v", req.Namespace, req.Name, err)
	}
	if err := s.client.Delete(ctx, &sp); err != nil {
		return nil, status.Errorf(codes.Internal, "deleting scaling policy: %v", err)
	}
	return &emptypb.Empty{}, nil
}

func (s *Server) GetScalingState(ctx context.Context, req *pb.GetScalingStateRequest) (*pb.ScalingState, error) {
	var sp autoscalingv1alpha1.ScalingPolicy
	key := types.NamespacedName{Name: req.Name, Namespace: req.Namespace}
	if err := s.client.Get(ctx, key, &sp); err != nil {
		return nil, status.Errorf(codes.NotFound, "scaling policy %s/%s not found: %v", req.Namespace, req.Name, err)
	}

	state := &pb.ScalingState{
		CurrentReplicas: sp.Status.CurrentReplicas,
		DesiredReplicas: sp.Status.DesiredReplicas,
	}
	if sp.Status.LastScaleTime != nil {
		state.LastScaleTime = timestamppb.New(sp.Status.LastScaleTime.Time)
	}
	if sp.Status.PredictedLoad != nil {
		state.PredictedLoad = *sp.Status.PredictedLoad
	}
	if sp.Status.CostPerHour != nil {
		state.CostPerHour = *sp.Status.CostPerHour
	}
	for _, as := range sp.Status.ActiveSignals {
		state.ActiveSignals = append(state.ActiveSignals, &pb.SignalStatusProto{
			Type:         string(as.Type),
			Name:         as.Name,
			CurrentValue: as.CurrentValue,
			Healthy:      as.Healthy,
			Error:        as.Error,
		})
	}
	return state, nil
}

func (s *Server) GetScalingHistory(ctx context.Context, req *pb.GetScalingHistoryRequest) (*pb.ScalingHistoryResponse, error) {
	if s.eventStore == nil {
		return nil, status.Error(codes.Unimplemented, "event store not configured")
	}

	from := time.Now().Add(-24 * time.Hour)
	to := time.Now()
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

func (s *Server) TriggerOverride(ctx context.Context, req *pb.TriggerOverrideRequest) (*pb.OverrideResponse, error) {
	var sp autoscalingv1alpha1.ScalingPolicy
	key := types.NamespacedName{Name: req.Name, Namespace: req.Namespace}
	if err := s.client.Get(ctx, key, &sp); err != nil {
		return nil, status.Errorf(codes.NotFound, "scaling policy %s/%s not found: %v", req.Namespace, req.Name, err)
	}

	if req.Replicas < 0 {
		return &pb.OverrideResponse{Accepted: false, Message: "replicas must be non-negative"}, nil
	}

	// Apply override by updating the min/max temporarily.
	sp.Spec.MinReplicas = &req.Replicas
	sp.Spec.MaxReplicas = req.Replicas
	if err := s.client.Update(ctx, &sp); err != nil {
		return nil, status.Errorf(codes.Internal, "applying override: %v", err)
	}

	return &pb.OverrideResponse{
		Accepted: true,
		Message:  fmt.Sprintf("Override applied: %d replicas for %s", req.Replicas, req.Duration),
	}, nil
}

func (s *Server) AlertmanagerWebhook(ctx context.Context, req *pb.AlertmanagerPayload) (*pb.WebhookResponse, error) {
	processed := 0
	for _, alert := range req.Alerts {
		if alert.Status == "firing" {
			policyName := alert.Labels["scaling_policy"]
			namespace := alert.Labels["namespace"]
			if policyName != "" && namespace != "" {
				processed++
			}
		}
	}
	return &pb.WebhookResponse{
		Processed: true,
		Message:   fmt.Sprintf("Processed %d alerts", processed),
	}, nil
}

// Conversion helpers

func scalingPolicyToProto(sp *autoscalingv1alpha1.ScalingPolicy) *pb.ScalingPolicyProto {
	p := &pb.ScalingPolicyProto{
		Name:      sp.Name,
		Namespace: sp.Namespace,
		TargetRef: &pb.TargetRef{
			ApiVersion: sp.Spec.TargetRef.APIVersion,
			Kind:       sp.Spec.TargetRef.Kind,
			Name:       sp.Spec.TargetRef.Name,
		},
		MaxReplicas: sp.Spec.MaxReplicas,
	}

	if sp.Spec.MinReplicas != nil {
		p.MinReplicas = *sp.Spec.MinReplicas
	}

	for _, sig := range sp.Spec.Signals {
		ps := &pb.SignalConfigProto{
			Type:   string(sig.Type),
			Query:  sig.Query,
			Source: sig.Source,
			Topic:  sig.Topic,
			ConsumerGroup: sig.ConsumerGroup,
			Url:    sig.URL,
			JsonPath: sig.JSONPath,
			Weight: sig.Weight,
		}
		if sig.TargetValue != nil {
			ps.TargetValue = *sig.TargetValue
		}
		if sig.TargetDepth != nil {
			ps.TargetDepth = *sig.TargetDepth
		}
		p.Signals = append(p.Signals, ps)
	}

	if sp.Spec.Prediction != nil {
		p.Prediction = &pb.PredictionConfigProto{
			Enabled:        sp.Spec.Prediction.Enabled,
			LookbackDays:   int32(sp.Spec.Prediction.LookbackDays),
			HorizonMinutes: int32(sp.Spec.Prediction.HorizonMinutes),
			SeasonLength:   int32(sp.Spec.Prediction.SeasonLength),
		}
	}

	if sp.Spec.CostOptimization != nil {
		p.CostOptimization = &pb.CostOptimizationConfigProto{
			PreferSpot:        sp.Spec.CostOptimization.PreferSpot,
			MaxSpotPercentage: int32(sp.Spec.CostOptimization.MaxSpotPercentage),
		}
	}

	if sp.Spec.Policies != nil {
		pp := &pb.ScalingPoliciesProto{
			CooldownSeconds:     int32(sp.Spec.Policies.CooldownSeconds),
			MaxScaleUpPercent:   int32(sp.Spec.Policies.MaxScaleUpPercent),
			MaxScaleDownPercent: int32(sp.Spec.Policies.MaxScaleDownPercent),
		}
		for _, sched := range sp.Spec.Policies.Schedules {
			ps := &pb.SchedulePolicyProto{
				Name:        sched.Name,
				Cron:        sched.Cron,
				Duration:    sched.Duration,
				MinReplicas: sched.MinReplicas,
			}
			if sched.MaxReplicas != nil {
				ps.MaxReplicas = *sched.MaxReplicas
			}
			pp.Schedules = append(pp.Schedules, ps)
		}
		p.Policies = pp
	}

	p.Status = &pb.ScalingStatusProto{
		CurrentReplicas: sp.Status.CurrentReplicas,
		DesiredReplicas: sp.Status.DesiredReplicas,
	}
	if sp.Status.LastScaleTime != nil {
		p.Status.LastScaleTime = timestamppb.New(sp.Status.LastScaleTime.Time)
	}
	if sp.Status.PredictedLoad != nil {
		p.Status.PredictedLoad = *sp.Status.PredictedLoad
	}
	if sp.Status.CostPerHour != nil {
		p.Status.CostPerHour = *sp.Status.CostPerHour
	}
	for _, as := range sp.Status.ActiveSignals {
		p.Status.ActiveSignals = append(p.Status.ActiveSignals, &pb.SignalStatusProto{
			Type:         string(as.Type),
			Name:         as.Name,
			CurrentValue: as.CurrentValue,
			Healthy:      as.Healthy,
			Error:        as.Error,
		})
	}

	return p
}

func protoToScalingPolicy(p *pb.ScalingPolicyProto) autoscalingv1alpha1.ScalingPolicy {
	sp := autoscalingv1alpha1.ScalingPolicy{
		ObjectMeta: metav1.ObjectMeta{
			Name:      p.Name,
			Namespace: p.Namespace,
		},
		Spec: autoscalingv1alpha1.ScalingPolicySpec{
			TargetRef: autoscalingv1alpha1.CrossVersionObjectReference{
				APIVersion: p.TargetRef.GetApiVersion(),
				Kind:       p.TargetRef.GetKind(),
				Name:       p.TargetRef.GetName(),
			},
			MaxReplicas: p.MaxReplicas,
		},
	}

	if p.MinReplicas > 0 {
		sp.Spec.MinReplicas = &p.MinReplicas
	}

	for _, sig := range p.Signals {
		sc := autoscalingv1alpha1.SignalConfig{
			Type:          autoscalingv1alpha1.SignalType(sig.Type),
			Query:         sig.Query,
			Source:        sig.Source,
			Topic:         sig.Topic,
			ConsumerGroup: sig.ConsumerGroup,
			URL:           sig.Url,
			JSONPath:      sig.JsonPath,
			Weight:        sig.Weight,
		}
		if sig.TargetValue != 0 {
			tv := sig.TargetValue
			sc.TargetValue = &tv
		}
		if sig.TargetDepth != 0 {
			td := sig.TargetDepth
			sc.TargetDepth = &td
		}
		sp.Spec.Signals = append(sp.Spec.Signals, sc)
	}

	if p.Prediction != nil {
		sp.Spec.Prediction = &autoscalingv1alpha1.PredictionConfig{
			Enabled:        p.Prediction.Enabled,
			LookbackDays:   int(p.Prediction.LookbackDays),
			HorizonMinutes: int(p.Prediction.HorizonMinutes),
			SeasonLength:   int(p.Prediction.SeasonLength),
		}
	}

	if p.CostOptimization != nil {
		sp.Spec.CostOptimization = &autoscalingv1alpha1.CostOptimizationConfig{
			PreferSpot:        p.CostOptimization.PreferSpot,
			MaxSpotPercentage: int(p.CostOptimization.MaxSpotPercentage),
		}
	}

	if p.Policies != nil {
		sp.Spec.Policies = &autoscalingv1alpha1.ScalingPolicies{
			CooldownSeconds:     int(p.Policies.CooldownSeconds),
			MaxScaleUpPercent:   int(p.Policies.MaxScaleUpPercent),
			MaxScaleDownPercent: int(p.Policies.MaxScaleDownPercent),
		}
		for _, sched := range p.Policies.Schedules {
			s := autoscalingv1alpha1.SchedulePolicy{
				Name:        sched.Name,
				Cron:        sched.Cron,
				Duration:    sched.Duration,
				MinReplicas: sched.MinReplicas,
			}
			if sched.MaxReplicas > 0 {
				mr := sched.MaxReplicas
				s.MaxReplicas = &mr
			}
			sp.Spec.Policies.Schedules = append(sp.Spec.Policies.Schedules, s)
		}
	}

	return sp
}
