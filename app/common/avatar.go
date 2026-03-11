package common

import "github.com/ranxx/go-server-template/config"

/*
/Users/axing/Code/social-app/list1/MemojG3_2.png /Users/axing/Code/social-app/list1/MemojG3_3.png /Users/axing/Code/social-app/list1/MemojG3_4.png /Users/axing/Code/social-app/list1/MemojG3_5.png /Users/axing/Code/social-app/list1/MemojG3_6.png /Users/axing/Code/social-app/list1/MemojG3_7.png /Users/axing/Code/social-app/list1/MemojG3_8.png /Users/axing/Code/social-app/list1/MemojG3_9.png /Users/axing/Code/social-app/list1/MemojG3_10.png /Users/axing/Code/social-app/list1/MemojG3_11.png /Users/axing/Code/social-app/list1/MemojG3_12.png /Users/axing/Code/social-app/list1/MemojG3_13.png /Users/axing/Code/social-app/list1/MemojG3_14.png /Users/axing/Code/social-app/list1/MemojG1_1.png /Users/axing/Code/social-app/list1/MemojG1_2.png /Users/axing/Code/social-app/list1/MemojG1_3.png /Users/axing/Code/social-app/list1/MemojG1_4.png /Users/axing/Code/social-app/list1/MemojG1_5.png /Users/axing/Code/social-app/list1/MemojG1_6.png /Users/axing/Code/social-app/list1/MemojG1_7.png /Users/axing/Code/social-app/list1/MemojG1_8.png /Users/axing/Code/social-app/list1/MemojG1_9.png /Users/axing/Code/social-app/list1/MemojG1_10.png /Users/axing/Code/social-app/list1/MemojG1_11.png /Users/axing/Code/social-app/list1/MemojG1_12.png /Users/axing/Code/social-app/list1/MemojG1_13.png /Users/axing/Code/social-app/list1/MemojG1_14.png /Users/axing/Code/social-app/list1/MemojG2_1.png /Users/axing/Code/social-app/list1/MemojG2_2.png /Users/axing/Code/social-app/list1/MemojG2_3.png /Users/axing/Code/social-app/list1/MemojG2_4.png /Users/axing/Code/social-app/list1/MemojG2_5.png /Users/axing/Code/social-app/list1/MemojG2_6.png /Users/axing/Code/social-app/list1/MemojG2_7.png /Users/axing/Code/social-app/list1/MemojG2_8.png /Users/axing/Code/social-app/list1/MemojG2_9.png /Users/axing/Code/social-app/list1/MemojG2_10.png /Users/axing/Code/social-app/list1/MemojG2_11.png /Users/axing/Code/social-app/list1/MemojG2_12.png /Users/axing/Code/social-app/list1/MemojG2_13.png /Users/axing/Code/social-app/list1/MemojG2_14.png /Users/axing/Code/social-app/list1/MemojG3_1.png

MemojG1_1.png - MemojG1_14.png
MemojG2_1.png - MemojG2_14.png
MemojG3_1.png - MemojG3_14.png

MemojG3_2.png
default1

头像列表cdn url：

https://d3n71j0730bm1x.cloudfront.net/Template/Avatar/List1/ + 文件名
*/
var (
	avatarList = []string{
		"default1.png",
		"MemojiG1_1.png",
		"MemojiG1_2.png",
		"MemojiG1_3.png",
		"MemojiG1_4.png",
		"MemojiG1_5.png",
		"MemojiG1_6.png",
		"MemojiG1_7.png",
		"MemojiG1_8.png",
		"MemojiG1_9.png",
		"MemojiG1_10.png",
		"MemojiG1_11.png",
		"MemojiG1_12.png",
		"MemojiG1_13.png",
		"MemojiG1_14.png",
		"MemojiG2_1.png",
		"MemojiG2_2.png",
		"MemojiG2_3.png",
		"MemojiG2_4.png",
		"MemojiG2_5.png",
		"MemojiG2_6.png",
		"MemojiG2_7.png",
		"MemojiG2_8.png",
		"MemojiG2_9.png",
		"MemojiG2_10.png",
		"MemojiG2_11.png",
		"MemojiG2_12.png",
		"MemojiG2_13.png",
		"MemojiG2_14.png",
		"MemojiG3_1.png",
		"MemojiG3_2.png",
		"MemojiG3_3.png",
		"MemojiG3_4.png",
		"MemojiG3_5.png",
		"MemojiG3_6.png",
		"MemojiG3_7.png",
		"MemojiG3_8.png",
		"MemojiG3_9.png",
		"MemojiG3_10.png",
		"MemojiG3_11.png",
		"MemojiG3_12.png",
		"MemojiG3_13.png",
		"MemojiG3_14.png",
	}
)

// GetDefaultAvatar 获取默认头像地址
func GetDefaultAvatar() string {
	return config.GetConfig().S3.AvatarURL + "default1.png"
}
