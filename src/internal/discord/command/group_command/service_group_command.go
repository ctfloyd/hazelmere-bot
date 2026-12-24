package group_command

import (
	"errors"
	"fmt"
	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
	"github.com/ctfloyd/hazelmere-api/src/pkg/client"
	"strings"
)

var ErrGroupNotTracked = errors.New("group is not tracked")
var ErrNoGroupsTracked = errors.New("no groups are tracked")
var ErrAmbiguousGroup = errors.New("more than one tracked group matches that name")

type GroupCommandService interface {
	ResolveGroup(name string) (api.Group, error)
	GetProgress(groupId string, hours int) (api.GroupProgress, error)
	CreateGoal(groupId string, request api.CreateGroupGoalRequest) (api.GroupGoal, error)
	GetGoals(groupId string) ([]api.GroupGoal, error)
	CancelGoal(goalId string) (api.GroupGoal, error)
	MoveGoal(goalId string, sequence int) (api.GroupGoal, error)
	RetargetGoal(goalId string, request api.RetargetGroupGoalRequest) (api.GroupGoal, error)
}

type groupCommandService struct {
	hazelmere *client.Hazelmere
}

func NewGroupCommandService(hazelmere *client.Hazelmere) GroupCommandService {
	return &groupCommandService{hazelmere: hazelmere}
}

func (s *groupCommandService) ResolveGroup(name string) (api.Group, error) {
	response, err := s.hazelmere.Group.GetAllGroups()
	if err != nil {
		return api.Group{}, err
	}

	if len(response.Groups) == 0 {
		return api.Group{}, ErrNoGroupsTracked
	}

	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		if len(response.Groups) == 1 {
			return response.Groups[0], nil
		}
		return api.Group{}, ErrAmbiguousGroup
	}

	matches := make([]api.Group, 0, len(response.Groups))
	for _, group := range response.Groups {
		if strings.EqualFold(strings.TrimSpace(group.Name), trimmed) {
			matches = append(matches, group)
		}
	}

	switch len(matches) {
	case 0:
		return api.Group{}, fmt.Errorf("%w: %q", ErrGroupNotTracked, trimmed)
	case 1:
		return matches[0], nil
	default:
		return api.Group{}, fmt.Errorf("%w: %q exists at %d different sizes", ErrAmbiguousGroup, trimmed, len(matches))
	}
}

func (s *groupCommandService) GetProgress(groupId string, hours int) (api.GroupProgress, error) {
	response, err := s.hazelmere.GroupProgress.GetProgressForWindow(groupId, hours)
	if err != nil {
		return api.GroupProgress{}, err
	}

	return response.Progress, nil
}

func (s *groupCommandService) CreateGoal(groupId string, request api.CreateGroupGoalRequest) (api.GroupGoal, error) {
	response, err := s.hazelmere.GroupGoal.CreateGoal(groupId, request)
	if err != nil {
		return api.GroupGoal{}, err
	}

	return response.Goal, nil
}

func (s *groupCommandService) GetGoals(groupId string) ([]api.GroupGoal, error) {
	response, err := s.hazelmere.GroupGoal.GetGoalsForGroup(groupId)
	if err != nil {
		return nil, err
	}

	return response.Goals, nil
}

func (s *groupCommandService) CancelGoal(goalId string) (api.GroupGoal, error) {
	response, err := s.hazelmere.GroupGoal.Cancel(goalId)
	if err != nil {
		return api.GroupGoal{}, err
	}

	return response.Goal, nil
}

func (s *groupCommandService) MoveGoal(goalId string, sequence int) (api.GroupGoal, error) {
	response, err := s.hazelmere.GroupGoal.Reorder(goalId, api.ReorderGroupGoalRequest{Sequence: sequence})
	if err != nil {
		return api.GroupGoal{}, err
	}

	return response.Goal, nil
}

func (s *groupCommandService) RetargetGoal(goalId string, request api.RetargetGroupGoalRequest) (api.GroupGoal, error) {
	response, err := s.hazelmere.GroupGoal.Retarget(goalId, request)
	if err != nil {
		return api.GroupGoal{}, err
	}

	return response.Goal, nil
}
