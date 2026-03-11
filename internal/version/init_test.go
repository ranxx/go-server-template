package version

import (
	"testing"

	"github.com/ranxx/go-server-template/internal/models"
)

func TestCheckUpdate(t *testing.T) {
	tests := []struct {
		name           string
		setupData      []*models.Version
		currentVer     string
		currentBuild   int64
		wantNeedUpdate bool
		wantIsInvalid  bool
	}{
		{
			name: "版本正常且已是最新",
			setupData: []*models.Version{
				{Version: "1.0.0", Build: 100, Publish: true, Invalid: false, Internal: false},
			},
			currentVer:     "1.0.0",
			currentBuild:   100,
			wantNeedUpdate: false,
			wantIsInvalid:  false,
		},
		{
			name: "发现更高版本(Version大)",
			setupData: []*models.Version{
				{Version: "1.0.0", Build: 100, Publish: true, Invalid: false, Internal: false},
				{Version: "1.0.1", Build: 101, Publish: true, Invalid: false, Internal: false},
			},
			currentVer:     "1.0.0",
			currentBuild:   100,
			wantNeedUpdate: true,
			wantIsInvalid:  false,
		},
		{
			name: "同Version发现更高Build",
			setupData: []*models.Version{
				{Version: "1.0.0", Build: 100, Publish: true, Invalid: false, Internal: false},
				{Version: "1.0.0", Build: 101, Publish: true, Invalid: false, Internal: false},
			},
			currentVer:     "1.0.0",
			currentBuild:   100,
			wantNeedUpdate: true,
			wantIsInvalid:  false,
		},
		{
			name: "当前版本已被禁用(Invalid)",
			setupData: []*models.Version{
				{Version: "1.0.0", Build: 100, Publish: true, Invalid: true, Internal: false},
			},
			currentVer:     "1.0.0",
			currentBuild:   100,
			wantNeedUpdate: false,
			wantIsInvalid:  true,
		},
		{
			name: "存在新版本但最新版设置了Skip",
			setupData: []*models.Version{
				{Version: "1.0.0", Build: 100, Publish: true, Invalid: false, Internal: false},
				{Version: "1.0.1", Build: 101, Publish: true, Invalid: false, Internal: false, Skip: true},
			},
			currentVer:     "1.0.0",
			currentBuild:   100,
			wantNeedUpdate: false,
			wantIsInvalid:  false,
		},
		{
			name: "存在内部测试版不应提示更新",
			setupData: []*models.Version{
				{Version: "1.0.0", Build: 100, Publish: true, Invalid: false, Internal: false},
				{Version: "1.1.0", Build: 200, Publish: true, Invalid: false, Internal: true},
			},
			currentVer:     "1.0.0",
			currentBuild:   100,
			wantNeedUpdate: false,
			wantIsInvalid:  false,
		},
		{
			name: "复杂版本号比较(1.10.0 > 1.2.0)",
			setupData: []*models.Version{
				{Version: "1.2.0", Build: 10, Publish: true, Invalid: false, Internal: false},
				{Version: "1.10.0", Build: 1, Publish: true, Invalid: false, Internal: false},
			},
			currentVer:     "1.2.0",
			currentBuild:   10,
			wantNeedUpdate: true,
			wantIsInvalid:  false,
		},
		{
			name: "当前版本是内部版本不应提示更新",
			setupData: []*models.Version{
				{Version: "1.3.0", Build: 10, Publish: true, Invalid: false, Internal: true},
				{Version: "1.10.0", Build: 1, Publish: true, Invalid: false, Internal: false},
			},
			currentVer:     "1.3.0",
			currentBuild:   10,
			wantNeedUpdate: false,
			wantIsInvalid:  false,
		},
		{
			name: "当前版本是内部版本不应提示更新",
			setupData: []*models.Version{
				{Version: "1.3.0", Build: 1, Publish: true, Invalid: false, Internal: true},
				{Version: "1.10.0", Build: 1, Publish: true, Invalid: false, Internal: false},
			},
			currentVer:     "1.3.0",
			currentBuild:   10,
			wantNeedUpdate: false,
			wantIsInvalid:  false,
		},
		{
			name: "当前版本是内部版本不应提示更新",
			setupData: []*models.Version{
				{Version: "1.0.0", Build: 1, Publish: false, Invalid: false, Internal: true, Skip: true},
				{Version: "1.10.0", Build: 1, Publish: true, Invalid: false, Internal: false},
			},
			currentVer:     "1.0.0",
			currentBuild:   10,
			wantNeedUpdate: false,
			wantIsInvalid:  false,
		},
		{
			name: "复杂版本号比较(1.10.0 > 1.1.0)",
			setupData: []*models.Version{
				{Version: "1.0.0", Build: 1, Publish: false, Invalid: false, Internal: true, Skip: true},
				{Version: "1.10.0", Build: 1, Publish: true, Invalid: false, Internal: false},
			},
			currentVer:     "1.1.0",
			currentBuild:   10,
			wantNeedUpdate: true,
			wantIsInvalid:  false,
		},
		{
			name: "存在新版本但最新版设置了Skip",
			setupData: []*models.Version{
				{Version: "1.0.0", Build: 1, Publish: false, Invalid: false, Internal: true, Skip: true},
				{Version: "1.10.0", Build: 1, Publish: true, Invalid: false, Internal: false, Skip: true},
			},
			currentVer:     "1.1.0",
			currentBuild:   10,
			wantNeedUpdate: false,
			wantIsInvalid:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rw.Lock()
			ss = tt.setupData
			mm = make(map[int64]*models.Version)
			for i, v := range ss {
				v.ID = int64(i + 1)
				mm[v.ID] = v
			}
			rw.Unlock()

			needUpdate, isInvalid, err := CheckUpdate(tt.currentVer, tt.currentBuild)
			if err != nil {
				t.Errorf("CheckUpdate() error = %v", err)
				return
			}
			if needUpdate != tt.wantNeedUpdate {
				t.Errorf("CheckUpdate() needUpdate = %v, want %v", needUpdate, tt.wantNeedUpdate)
			}
			if isInvalid != tt.wantIsInvalid {
				t.Errorf("CheckUpdate() isInvalid = %v, want %v", isInvalid, tt.wantIsInvalid)
			}
		})
	}
}
