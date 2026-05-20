package service

import (
	"context"
	"time"

	"github.com/hashicorp/golang-lru/v2/expirable"
	"github.com/jd-opensource/joylive-control-plane/internal/model"
	"github.com/jd-opensource/joylive-control-plane/internal/repository"
	"github.com/jd-opensource/joylive-control-plane/pkg/config"
)

type LaneService interface {
	GetLanes(ctx context.Context) (*model.LaneSpaceDetails, error)
	GetLaneSpaces(ctx context.Context) (*model.LaneSpaceBaseInfos, error)
	GetLaneSpaceDetail(ctx context.Context, spaceId, spaceVersion string) (*model.LaneSpaceDetail, error)
}

func NewLaneService(
	service *Service,
	laneRepository repository.LaneRepository,
	spaceService SpaceService,
	svcService SvcService,
) LaneService {
	cacheSize := service.conf.GetString("cache.size")
	cacheSizeNum := config.GetIntOrDefault(cacheSize, 500)
	cacheTimeout := service.conf.GetString("cache.timeout")
	cacheTimeoutNum := config.GetIntOrDefault(cacheTimeout, 10000)
	return &laneService{
		Service:        service,
		laneRepository: laneRepository,
		spaceService:   spaceService,
		svcService:     svcService,
		cache:          expirable.NewLRU[string, *model.LaneSpaceDetails](cacheSizeNum, nil, time.Duration(cacheTimeoutNum)*time.Millisecond),
	}
}

type laneService struct {
	*Service
	laneRepository repository.LaneRepository
	spaceService   SpaceService
	svcService     SvcService
	cache          *expirable.LRU[string, *model.LaneSpaceDetails]
}

func (s *laneService) GetLaneSpaces(ctx context.Context) (*model.LaneSpaceBaseInfos, error) {
	laneSpaces, err := s.laneRepository.GetLaneSpaces(ctx)
	if err != nil {
		return nil, err
	}

	laneSpaceBaseInfos := make([]*model.LaneSpaceBaseInfo, 0, len(laneSpaces))
	for _, laneSpace := range laneSpaces {
		laneSpaceBaseInfo := new(model.LaneSpaceBaseInfo)
		err := laneSpace.FillToBaseInfo(laneSpaceBaseInfo)
		if err != nil {
			return nil, err
		}
		laneSpaceBaseInfos = append(laneSpaceBaseInfos, laneSpaceBaseInfo)
	}

	return (*model.LaneSpaceBaseInfos)(&laneSpaceBaseInfos), nil
}

func (s *laneService) GetLaneSpaceDetail(ctx context.Context, spaceId, spaceVersion string) (*model.LaneSpaceDetail, error) {
	// step: 获取所有的泳道空间
	laneSpace, err := s.laneRepository.GetLaneSpaceById(ctx, spaceId)
	if err != nil {
		return nil, err
	}

	laneSpaceDetail := new(model.LaneSpaceDetail)
	err = s.FillToLaneSpaceDetail(ctx, laneSpace, laneSpaceDetail)
	if err != nil {
		return nil, err
	}

	return laneSpaceDetail, nil
}

func (s *laneService) FillToLaneSpaceDetail(ctx context.Context, laneSpace *model.LaneSpace, laneSpaceDetail *model.LaneSpaceDetail) error {
	err := laneSpace.FillToData(laneSpaceDetail)
	if err != nil {
		return err
	}

	// step: 遍历获取所有泳道空间下的泳道
	lanes, err := s.laneRepository.GetLanesBySpaceId(ctx, laneSpaceDetail.ID)
	if err != nil {
		return err
	}
	laneDatas := make([]*model.LaneData, 0, len(lanes))
	allLaneRuleDatas := make([]*model.LaneRuleData, 0)
	var ruleOrder int32 = 0
	var baseLaneData *model.LaneData                 // 记录指向基线泳道的指针
	laneSpaceServiceMap := make(map[string]struct{}) // 记录泳道空间下所有关联的service
	for _, lane := range lanes {
		laneData := new(model.LaneData)
		err := lane.FillToData(laneData)
		if err != nil {
			return err
		}
		// 基线泳道的处理逻辑
		if laneData.Code == model.BaseLaneCode {
			// 记录指向基线泳道的指针
			baseLaneData = laneData
			// 基线泳道为默认兜底泳道
			laneData.DefaultLane = true
		}
		if len(laneData.Services) > 0 {
			for _, service := range laneData.Services {
				laneSpaceServiceMap[service] = struct{}{}
			}
		}
		laneDatas = append(laneDatas, laneData)

		// 设置泳道规则
		if lane.Rules != nil {
			for _, laneRule := range *lane.Rules {
				laneRuleData := new(model.LaneRuleData)
				err := laneRule.FillToData(laneRuleData)
				if err != nil {
					return err
				}
				laneRuleData.LaneCode = lane.Code
				laneRuleData.Order = ruleOrder
				allLaneRuleDatas = append(allLaneRuleDatas, laneRuleData)
				// order自增
				ruleOrder++
			}
		}
	}

	// step: 设置基线泳道的service, 取值为【所有非基线泳道下的service的并集】
	if baseLaneData != nil {
		if len(laneSpaceServiceMap) > 0 {
			baseLaneServices := make([]string, 0, len(laneSpaceServiceMap))
			for service := range laneSpaceServiceMap {
				baseLaneServices = append(baseLaneServices, service)
			}
			baseLaneData.Services = baseLaneServices
		}
	}

	// step: 拉平设置泳道空间下的泳道及泳道规则
	laneSpaceDetail.Lanes = laneDatas
	laneSpaceDetail.Rules = allLaneRuleDatas
	return nil
}

func (s *laneService) GetLanes(ctx context.Context) (*model.LaneSpaceDetails, error) {
	// step: 获取所有的泳道空间
	laneSpaces, err := s.laneRepository.GetLaneSpaces(ctx)
	if err != nil {
		return nil, err
	}

	laneSpaceDatas := make([]*model.LaneSpaceDetail, 0, len(laneSpaces))
	for _, laneSpace := range laneSpaces {
		laneSpaceDetail := new(model.LaneSpaceDetail)

		// step: 填充泳道空间下泳道数据
		err = s.FillToLaneSpaceDetail(ctx, laneSpace, laneSpaceDetail)
		if err != nil {
			return nil, err
		}
		laneSpaceDatas = append(laneSpaceDatas, laneSpaceDetail)
	}

	return (*model.LaneSpaceDetails)(&laneSpaceDatas), nil
}
