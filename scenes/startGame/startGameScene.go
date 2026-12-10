package startGame

import (
	"image"
	_ "image/jpeg"
	"io"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/tinne26/etxt"

	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/assets"
	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/common"
)

type uploadedImageResult struct {
	name string
	img  *ebiten.Image
	err  error
}

type imageWithName struct {
	image *ebiten.Image
	name  string
}

type puzzleImage struct {
	previewImage *common.PreviewImage
	name         string
	x, y         float64
	baseScale    float64
	hovered      bool
	hoverScale   float64
}

type StartGameScene struct {
	images       []*puzzleImage
	uploadButton *common.Button
	uploadCh     chan uploadedImageResult
	gameImage    *common.GameImage
	text         *common.TextRenderer
	startDialog  *startGameDialog
	backBtn      *common.Button
}

func NewStartGameScene(gameImage *common.GameImage, context *common.SceneContext) *StartGameScene {
	images, err := loadImages(assets.Assets, "pictures")
	if err != nil {
		panic(err)
	}

	var puzzleImages []*puzzleImage

	screenWidth := float64(common.ScreenWidth)
	screenHeight := float64(common.ScreenHeight)

	text := common.NewTextRenderer(common.RobotoBoldFontName, common.TitleColor, 40, etxt.Center)

	baseScale := 0.32
	hoverScale := baseScale * 1.05

	numImages := len(images)

	if numImages > 0 {
		numCols := 5
		if numCols > numImages {
			numCols = numImages
		}

		numRows := (numImages + numCols - 1) / numCols

		topMargin := 86.0
		bottomMargin := 170.0
		leftMargin := 60.0
		rightMargin := 60.0

		availableWidth := screenWidth - leftMargin - rightMargin
		availableHeight := screenHeight - topMargin - bottomMargin

		maxImgWidthHover := 0.0
		maxImgHeightHover := 0.0
		for _, img := range images {
			w := float64(img.image.Bounds().Dx()) * hoverScale
			h := float64(img.image.Bounds().Dy()) * hoverScale
			if w > maxImgWidthHover {
				maxImgWidthHover = w
			}
			if h > maxImgHeightHover {
				maxImgHeightHover = h
			}
		}

		spacingX := (availableWidth - float64(numCols)*maxImgWidthHover) / float64(numCols+1)
		spacingY := (availableHeight - float64(numRows)*maxImgHeightHover) / float64(numRows+1)

		if spacingX < 10 {
			spacingX = 10
		}
		if spacingY < 10 {
			spacingY = 10
		}

		for i, img := range images {
			col := i % numCols
			row := i / numCols

			x := leftMargin + spacingX + float64(col)*(maxImgWidthHover+spacingX)
			y := topMargin + spacingY + float64(row)*(maxImgHeightHover+spacingY) + float64(row*8)

			previewImage := common.NewPreviewImage(
				img.image, x, y, baseScale,
				common.PreviewImageOption.WithBorderColor(common.PrimaryColor),
				common.PreviewImageOption.WithCaption(text, img.name, common.BodyTextColor))
			puzzleImages = append(puzzleImages, &puzzleImage{
				previewImage: previewImage,
				name:         img.name,
				x:            x,
				y:            y,
				baseScale:    baseScale,
				hoverScale:   hoverScale,
			})
		}
	}

	buttonY := screenHeight - 120.0

	return &StartGameScene{
		images:    puzzleImages,
		gameImage: gameImage,
		uploadCh:  make(chan uploadedImageResult, 1),
		uploadButton: common.NewButton(
			common.ButtonTypeNormal, common.ButtonColorPrimary, common.ButtonSizeBig,
			float32((screenWidth-284)/2), float32(buttonY),
			"Upload Image",
			common.ButtonOption.WithFontSize(20),
			common.ButtonOption.WithFontColor(common.PrimaryTextColor),
		),
		backBtn: common.NewButton(
			common.ButtonTypeNormal, common.ButtonColorSecondary, common.ButtonSizeSmall,
			20, 12,
			"Back",
			common.ButtonOption.WithFontSize(18),
			common.ButtonOption.WithFontColor(common.BodyTextColor),
			common.ButtonOption.WithOnClick(func() {
				context.SceneManager.SetScene("home")
			}),
		),
		text:        text,
		startDialog: newStartGameDialog(),
	}
}

func (s *StartGameScene) Init() {
	s.startDialog.open = false
}

func (s *StartGameScene) Update(context *common.SceneContext) error {
	select {
	case res := <-s.uploadCh:
		if res.err != nil {
			return res.err
		}
		if res.img != nil {
			s.startDialog.Open(res.img, res.name)
		}
	default:
	}

	mx, my := ebiten.CursorPosition()

	s.backBtn.Update(context)
	s.uploadButton.Update(context)

	if s.uploadButton.Clicked() {
		requestImageUpload(s.uploadCh)
	}

	if s.startDialog.IsOpen() {
		s.startDialog.Update(context)
		if s.startDialog.startClicked() {
			s.gameImage.SetPieceCount(s.startDialog.PieceCount())
			s.gameImage.SetImage(s.startDialog.ImageName(), s.startDialog.PreviewImage())
			context.SceneManager.SetScene("game")
			return nil
		}
		if s.startDialog.cancelClicked() {
			s.startDialog.Close()
		}
		return nil
	}

	for _, img := range s.images {
		if img.previewImage.IsPointInImage(float64(mx), float64(my)) {
			img.hovered = true
			context.Cursor = ebiten.CursorShapeCrosshair
		} else {
			img.hovered = false
		}
	}

	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		for _, img := range s.images {
			if img.previewImage.IsPointInImage(float64(mx), float64(my)) {
				s.startDialog.Open(img.previewImage.Image, img.name)
			}
		}
	}

	return nil
}

func (s *StartGameScene) Draw(screen *ebiten.Image, context *common.SceneContext) {
	common.DrawLinenBackground(screen)

	const headerH float32 = 64
	common.DrawSceneHeader(screen, headerH)

	s.text.SetColor(common.TitleColor)
	s.text.SetSize(30)
	s.text.SetAlign(etxt.Center)
	s.text.Draw(screen, "Select a Puzzle Image", common.ScreenWidth/2, 32)

	s.backBtn.Draw(screen)

	for _, img := range s.images {
		targetScale := img.baseScale
		if img.hovered {
			targetScale = img.hoverScale
		}
		img.previewImage.Scale += (targetScale - img.previewImage.Scale) * 0.15

		cardColor := common.SurfaceColor
		borderColor := common.BorderColor
		if img.hovered {
			cardColor = common.SurfaceHoverColor
			borderColor = common.PrimaryColor
		}

		img.previewImage.BGColor = cardColor
		img.previewImage.BorderColor = borderColor
		img.previewImage.Draw(screen)
	}

	s.text.SetColor(common.MutedTextColor)
	s.text.SetSize(16)
	if len(s.images) > 0 {
		lastImg := s.images[len(s.images)-1]
		imgH := float64(lastImg.previewImage.ScaledH)
		captionBottom := int(lastImg.y + imgH + 30)
		orY := (captionBottom + int(s.uploadButton.Y)) / 2
		s.text.DrawHorizontalCenter(screen, "OR", orY)
	} else {
		s.text.DrawHorizontalCenter(screen, "OR", 300)
	}

	s.uploadButton.Draw(screen)

	s.startDialog.Draw(screen)
}

func loadImages(fsys fs.FS, path string) ([]*imageWithName, error) {
	var images []*imageWithName

	err := fs.WalkDir(fsys, path, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			if ext := filepath.Ext(p); ext == ".jpg" || ext == ".jpeg" {
				img, err := loadJpegImageFromFS(fsys, p)
				if err != nil {
					return err
				}

				name := strings.TrimSuffix(filepath.Base(p), ext)

				images = append(images, &imageWithName{
					image: img,
					name:  name,
				})
			}
		}
		return nil
	})

	if err != nil {
		return nil, err
	}
	return images, nil
}

func loadJpegImageFromFS(fsys fs.FS, path string) (*ebiten.Image, error) {
	file, err := fsys.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	return decodeImage(file)
}

func decodeImage(r io.Reader) (*ebiten.Image, error) {
	img, _, err := image.Decode(r)
	if err != nil {
		return nil, err
	}
	return ebiten.NewImageFromImage(img), nil
}
