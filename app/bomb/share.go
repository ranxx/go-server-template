package bomb

import (
	"bytes"
	"context"
	"fmt"
	"html/template"
	"unicode/utf8"

	"github.com/ranxx/go-server-template/config"
	"github.com/ranxx/go-server-template/internal/bomb"
	"github.com/ranxx/go-server-template/internal/dao"
	"github.com/ranxx/go-server-template/internal/models"
	"github.com/ranxx/go-server-template/internal/storage"
	"github.com/ranxx/go-server-template/pkg/log"
)

// ShareData 分享页面数据
type ShareData struct {
	Title         string
	Description   string
	Image         string
	URL           string
	BombID        string
	TestFlightURL string
}

// GenerateShareImage 生成分享图片
func (b *Bomb) GenerateShareImage(ctx context.Context, user *models.User, item *models.Bomb) (string, error) {
	// 1. 获取用户头像
	var avatarBytes []byte
	var err error

	if user.Avatar != "" {
		// 从 URL 获取头像
		avatarBytes, err = bomb.FetchImageFromURL(user.Avatar)
		if err != nil {
			log.Logrus().WithError(err).Warn("failed to fetch avatar, using default")
			// 使用空头像
			avatarBytes = []byte{}
		}
	}

	// 2. 准备卡片数据
	// 限制用户名最多显示8个字节
	name := user.Name
	if len(name) > 6 {
		name = name[:6]
		// 确保截取后的字符串是有效的UTF-8
		for len(name) > 0 && !utf8.ValidString(name) {
			name = name[:len(name)-1]
		}
		name += "..."
	}
	log.Logrus().WithField("name", name).Info("generating share image for user")

	cardData := bomb.CardData{
		AvatarBase64: bomb.EncodeImageToBase64(avatarBytes),
		UserName:     fmt.Sprintf("@%s", name),
		UserDesc:     "dropped a Bomb!",
		MiddleLabel:  "Survive & Get up to",
		Currency:     "$",
		Amount:       item.Amount.String(), // 直接使用 Decimal 的 String 方法
		AmountLabel:  "Total Bombs: " + fmt.Sprintf("%d", item.Total),
	}

	// 3. 生成卡片图片
	generator := bomb.NewCardGenerator("template/bomb-share-image.svg.tpl")
	pngBytes, err := generator.GenerateCard(ctx, cardData)
	if err != nil {
		log.Logrus().WithError(err).Error("failed to generate card image")
		return "", fmt.Errorf("generate card image: %w", err)
	}

	fileName := fmt.Sprintf("%s.png", item.HashID)

	// 4. 上传到 S3
	cfg := config.GetConfig()
	imageKey := cfg.S3.BombKey + "/" + fileName
	// 使用 bytes.Reader 上传
	reader := bytes.NewReader(pngBytes)

	if err := storage.Get().Save(ctx, imageKey, fileName, int64(len(pngBytes)), reader); err != nil {
		log.Logrus().WithError(err).Error("failed to upload image to s3")
		return "", fmt.Errorf("upload to s3: %w", err)
	}

	// 5. 返回图片 URL
	imageURL := cfg.S3.BombURL + "/" + fileName
	log.Logrus().WithField("url", imageURL).Info("share image generated")

	return imageURL, nil
}

// GenerateShareHTML 生成分享页面 HTML
func (b *Bomb) GenerateShareHTML(ctx context.Context, host, hashid string) (string, error) {
	if hashid == "" {
		return "not found", nil
	}

	item, err := dao.GetBomb().GetByHashID(ctx, hashid)
	if err != nil {
		log.Logrus().Errorln(err)
		return "", err
	}

	if item == nil {
		log.Logrus().Errorln("bomb not found for hashid:", hashid)
		return "not found", nil
	}

	tmp, err := template.ParseFiles("template/bomb-share.html.tpl")
	if err != nil {
		log.Logrus().Errorln(err)
		return "", err
	}

	// 检查图片是否存在
	cfg := config.GetConfig()
	name := fmt.Sprintf("%s.png", hashid)
	imageKey := cfg.S3.BombKey + "/" + name
	imageURL := cfg.S3.BombURL + "/" + name

	// 尝试检查文件是否存在（通过 Get 方法）
	_, err = storage.Get().Get(ctx, imageKey)
	imageExists := err == nil

	// 如果图片不存在，使用默认图片
	if !imageExists {
		imageURL = "https://d3n71j0730bm1x.cloudfront.net/Template/RichLink/List1/bg2.png"
		user, _ := dao.GetUser().Get(ctx, item.UserID)
		go b.GenerateShareImage(context.Background(), user, item)
	}

	data := &ShareData{
		Title:         "Template: You got Bombed",
		Description:   "Join the fun with Jellyfish Bomb!",
		Image:         imageURL,
		URL:           fmt.Sprintf("%s/%s?id=%v", cfg.Bomb.ShareHost, hashid, item.ID),
		BombID:        item.ID,
		TestFlightURL: cfg.Apple.TestFlightURL,
	}

	var htmlBuf bytes.Buffer
	if err := tmp.Execute(&htmlBuf, data); err != nil {
		log.Logrus().Errorln(err)
		return "", err
	}

	return htmlBuf.String(), nil
}
