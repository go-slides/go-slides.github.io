package playground

import "maps"

// The design mode's words, in the twelve languages, merged into the catalogues
// at start-up as the theme editor's are (i18n_theme.go).
func init() {
	for l, m := range map[Lang]map[Key]string{
		LangEN: designEN, LangFR: designFR, LangDE: designDE, LangES: designES, LangIT: designIT, LangPT: designPT,
		LangPL: designPL, LangUK: designUK, LangRU: designRU, LangZH: designZH, LangKO: designKO, LangJA: designJA,
	} {
		maps.Copy(catalogs[l], m)
	}
}

var designEN = map[Key]string{
	KLblDesign:           "Design",
	KTipDesign:           "Design mode: click an image in the preview and drag its handles to resize it. The Markdown follows, as one undo step.",
	KDesignLockTip:       "Locked: a template makes this image. Edit the Markdown or the template to change it.",
	KStatusDesignResized: "Resized the image. Undo goes back.",
	KDesignStale:         "The deck changed since the preview was drawn: nothing was resized. Try again once the preview has caught up.",
	KDesignUnsafe:        "The text around the image would read differently with that size: edit the Markdown by hand.",
	KDesignUnsupported:   "The renderer ignores that size on this image: edit the Markdown by hand.",
	KDesignLocked:        "This image is made by a template: edit the Markdown or the template.",
	KDesignBadSize:       "That size cannot be written: nothing was resized.",
	KDesignNoTarget:      "That image is no longer in the deck: nothing was resized.",
	KDesignParse:         "The deck does not parse: fix the listed problems, then resize.",
	KDesignBadRequest:    "The gesture was not understood: nothing was resized.",
	KDesignWorkerError:   "The resize could not be planned: %s",
}

var designFR = map[Key]string{
	KLblDesign:           "Conception",
	KTipDesign:           "Mode conception : cliquez sur une image dans l’aperçu et tirez ses poignées pour la redimensionner. Le Markdown suit, en une seule étape d’annulation.",
	KDesignLockTip:       "Verrouillée : un modèle produit cette image. Modifiez le Markdown ou le modèle pour la changer.",
	KStatusDesignResized: "Image redimensionnée. Annuler revient en arrière.",
	KDesignStale:         "Le diaporama a changé depuis le dessin de l’aperçu : rien n’a été redimensionné. Réessayez quand l’aperçu aura rattrapé le texte.",
	KDesignUnsafe:        "Le texte autour de l’image serait lu autrement avec cette taille : modifiez le Markdown à la main.",
	KDesignUnsupported:   "Le moteur de rendu ignore cette taille sur cette image : modifiez le Markdown à la main.",
	KDesignLocked:        "Cette image vient d’un modèle : modifiez le Markdown ou le modèle.",
	KDesignBadSize:       "Cette taille ne peut pas être écrite : rien n’a été redimensionné.",
	KDesignNoTarget:      "Cette image n’est plus dans le diaporama : rien n’a été redimensionné.",
	KDesignParse:         "Le diaporama ne se lit pas : corrigez les problèmes listés, puis redimensionnez.",
	KDesignBadRequest:    "Le geste n’a pas été compris : rien n’a été redimensionné.",
	KDesignWorkerError:   "Le redimensionnement n’a pas pu être préparé : %s",
}

var designDE = map[Key]string{
	KLblDesign:           "Gestalten",
	KTipDesign:           "Gestaltungsmodus: Klicken Sie in der Vorschau auf ein Bild und ziehen Sie an seinen Griffen, um es zu skalieren. Das Markdown folgt, als ein einziger Rückgängig-Schritt.",
	KDesignLockTip:       "Gesperrt: Dieses Bild stammt aus einer Vorlage. Ändern Sie das Markdown oder die Vorlage.",
	KStatusDesignResized: "Bild skaliert. Rückgängig macht es rückgängig.",
	KDesignStale:         "Die Präsentation hat sich seit dem Zeichnen der Vorschau geändert: nichts wurde skaliert. Versuchen Sie es erneut, sobald die Vorschau nachgezogen hat.",
	KDesignUnsafe:        "Der Text um das Bild würde mit dieser Größe anders gelesen: bearbeiten Sie das Markdown von Hand.",
	KDesignUnsupported:   "Der Renderer ignoriert diese Größe bei diesem Bild: bearbeiten Sie das Markdown von Hand.",
	KDesignLocked:        "Dieses Bild stammt aus einer Vorlage: ändern Sie das Markdown oder die Vorlage.",
	KDesignBadSize:       "Diese Größe lässt sich nicht schreiben: nichts wurde skaliert.",
	KDesignNoTarget:      "Dieses Bild ist nicht mehr in der Präsentation: nichts wurde skaliert.",
	KDesignParse:         "Die Präsentation lässt sich nicht lesen: beheben Sie die aufgelisteten Probleme und skalieren Sie dann.",
	KDesignBadRequest:    "Die Geste wurde nicht verstanden: nichts wurde skaliert.",
	KDesignWorkerError:   "Die Größenänderung konnte nicht geplant werden: %s",
}

var designES = map[Key]string{
	KLblDesign:           "Diseño",
	KTipDesign:           "Modo diseño: haga clic en una imagen de la vista previa y arrastre sus tiradores para cambiar su tamaño. El Markdown la sigue, en un solo paso de deshacer.",
	KDesignLockTip:       "Bloqueada: una plantilla genera esta imagen. Edite el Markdown o la plantilla para cambiarla.",
	KStatusDesignResized: "Imagen redimensionada. Deshacer lo revierte.",
	KDesignStale:         "La presentación cambió desde que se dibujó la vista previa: no se redimensionó nada. Inténtelo de nuevo cuando la vista previa se haya puesto al día.",
	KDesignUnsafe:        "El texto que rodea la imagen se leería de otro modo con ese tamaño: edite el Markdown a mano.",
	KDesignUnsupported:   "El renderizador ignora ese tamaño en esta imagen: edite el Markdown a mano.",
	KDesignLocked:        "Esta imagen la genera una plantilla: edite el Markdown o la plantilla.",
	KDesignBadSize:       "Ese tamaño no se puede escribir: no se redimensionó nada.",
	KDesignNoTarget:      "Esa imagen ya no está en la presentación: no se redimensionó nada.",
	KDesignParse:         "La presentación no se puede leer: corrija los problemas indicados y vuelva a redimensionar.",
	KDesignBadRequest:    "No se entendió el gesto: no se redimensionó nada.",
	KDesignWorkerError:   "No se pudo preparar el cambio de tamaño: %s",
}

var designIT = map[Key]string{
	KLblDesign:           "Progettazione",
	KTipDesign:           "Modalità progettazione: fai clic su un’immagine nell’anteprima e trascina le sue maniglie per ridimensionarla. Il Markdown la segue, in un unico passo di annullamento.",
	KDesignLockTip:       "Bloccata: un modello genera questa immagine. Modifica il Markdown o il modello per cambiarla.",
	KStatusDesignResized: "Immagine ridimensionata. Annulla torna indietro.",
	KDesignStale:         "La presentazione è cambiata da quando è stata disegnata l’anteprima: nulla è stato ridimensionato. Riprova quando l’anteprima si sarà aggiornata.",
	KDesignUnsafe:        "Il testo intorno all’immagine verrebbe letto in modo diverso con quella dimensione: modifica il Markdown a mano.",
	KDesignUnsupported:   "Il renderer ignora quella dimensione su questa immagine: modifica il Markdown a mano.",
	KDesignLocked:        "Questa immagine è generata da un modello: modifica il Markdown o il modello.",
	KDesignBadSize:       "Quella dimensione non può essere scritta: nulla è stato ridimensionato.",
	KDesignNoTarget:      "Quell’immagine non è più nella presentazione: nulla è stato ridimensionato.",
	KDesignParse:         "La presentazione non si legge: correggi i problemi elencati, poi ridimensiona.",
	KDesignBadRequest:    "Il gesto non è stato capito: nulla è stato ridimensionato.",
	KDesignWorkerError:   "Non è stato possibile preparare il ridimensionamento: %s",
}

var designPT = map[Key]string{
	KLblDesign:           "Design",
	KTipDesign:           "Modo de design: clique numa imagem da pré-visualização e arraste as suas alças para a redimensionar. O Markdown acompanha, num único passo de desfazer.",
	KDesignLockTip:       "Bloqueada: um modelo gera esta imagem. Edite o Markdown ou o modelo para a alterar.",
	KStatusDesignResized: "Imagem redimensionada. Desfazer volta atrás.",
	KDesignStale:         "A apresentação mudou desde que a pré-visualização foi desenhada: nada foi redimensionado. Tente de novo quando a pré-visualização se atualizar.",
	KDesignUnsafe:        "O texto em volta da imagem seria lido de outra forma com esse tamanho: edite o Markdown à mão.",
	KDesignUnsupported:   "O renderizador ignora esse tamanho nesta imagem: edite o Markdown à mão.",
	KDesignLocked:        "Esta imagem é gerada por um modelo: edite o Markdown ou o modelo.",
	KDesignBadSize:       "Esse tamanho não pode ser escrito: nada foi redimensionado.",
	KDesignNoTarget:      "Essa imagem já não está na apresentação: nada foi redimensionado.",
	KDesignParse:         "A apresentação não é lida: corrija os problemas listados e depois redimensione.",
	KDesignBadRequest:    "O gesto não foi compreendido: nada foi redimensionado.",
	KDesignWorkerError:   "Não foi possível preparar o redimensionamento: %s",
}

var designPL = map[Key]string{
	KLblDesign:           "Projekt",
	KTipDesign:           "Tryb projektowania: kliknij obraz w podglądzie i przeciągnij jego uchwyty, aby zmienić rozmiar. Markdown podąża za zmianą, jako jeden krok cofania.",
	KDesignLockTip:       "Zablokowany: ten obraz tworzy szablon. Aby go zmienić, edytuj Markdown lub szablon.",
	KStatusDesignResized: "Zmieniono rozmiar obrazu. Cofnij przywraca poprzedni.",
	KDesignStale:         "Prezentacja zmieniła się od narysowania podglądu: nic nie zmieniono. Spróbuj ponownie, gdy podgląd nadąży.",
	KDesignUnsafe:        "Tekst wokół obrazu byłby przy tym rozmiarze odczytany inaczej: edytuj Markdown ręcznie.",
	KDesignUnsupported:   "Renderer ignoruje ten rozmiar przy tym obrazie: edytuj Markdown ręcznie.",
	KDesignLocked:        "Ten obraz tworzy szablon: edytuj Markdown lub szablon.",
	KDesignBadSize:       "Nie można zapisać tego rozmiaru: nic nie zmieniono.",
	KDesignNoTarget:      "Tego obrazu nie ma już w prezentacji: nic nie zmieniono.",
	KDesignParse:         "Prezentacji nie da się odczytać: popraw wymienione problemy, a potem zmień rozmiar.",
	KDesignBadRequest:    "Nie zrozumiano gestu: nic nie zmieniono.",
	KDesignWorkerError:   "Nie udało się zaplanować zmiany rozmiaru: %s",
}

var designUK = map[Key]string{
	KLblDesign:           "Дизайн",
	KTipDesign:           "Режим дизайну: клацніть зображення в попередньому перегляді та потягніть за його маркери, щоб змінити розмір. Markdown змінюється слідом, одним кроком скасування.",
	KDesignLockTip:       "Заблоковано: це зображення створює шаблон. Щоб змінити його, відредагуйте Markdown або шаблон.",
	KStatusDesignResized: "Розмір зображення змінено. Скасування повертає назад.",
	KDesignStale:         "Презентація змінилася після відображення попереднього перегляду: нічого не змінено. Спробуйте ще раз, коли перегляд оновиться.",
	KDesignUnsafe:        "Текст навколо зображення читався б інакше з таким розміром: відредагуйте Markdown вручну.",
	KDesignUnsupported:   "Засіб відображення ігнорує такий розмір для цього зображення: відредагуйте Markdown вручну.",
	KDesignLocked:        "Це зображення створює шаблон: відредагуйте Markdown або шаблон.",
	KDesignBadSize:       "Такий розмір не можна записати: нічого не змінено.",
	KDesignNoTarget:      "Цього зображення вже немає в презентації: нічого не змінено.",
	KDesignParse:         "Презентацію не вдається прочитати: виправте перелічені проблеми, а потім змініть розмір.",
	KDesignBadRequest:    "Жест не зрозуміло: нічого не змінено.",
	KDesignWorkerError:   "Не вдалося спланувати зміну розміру: %s",
}

var designRU = map[Key]string{
	KLblDesign:           "Дизайн",
	KTipDesign:           "Режим дизайна: щёлкните изображение в предпросмотре и потяните за его маркеры, чтобы изменить размер. Markdown меняется следом, одним шагом отмены.",
	KDesignLockTip:       "Заблокировано: это изображение создаёт шаблон. Чтобы изменить его, отредактируйте Markdown или шаблон.",
	KStatusDesignResized: "Размер изображения изменён. Отмена вернёт назад.",
	KDesignStale:         "Презентация изменилась после отрисовки предпросмотра: ничего не изменено. Повторите, когда предпросмотр обновится.",
	KDesignUnsafe:        "Текст вокруг изображения читался бы иначе с таким размером: отредактируйте Markdown вручную.",
	KDesignUnsupported:   "Средство отрисовки игнорирует такой размер у этого изображения: отредактируйте Markdown вручную.",
	KDesignLocked:        "Это изображение создаёт шаблон: отредактируйте Markdown или шаблон.",
	KDesignBadSize:       "Такой размер нельзя записать: ничего не изменено.",
	KDesignNoTarget:      "Этого изображения больше нет в презентации: ничего не изменено.",
	KDesignParse:         "Презентацию не удаётся прочитать: исправьте перечисленные проблемы, затем измените размер.",
	KDesignBadRequest:    "Жест не понят: ничего не изменено.",
	KDesignWorkerError:   "Не удалось спланировать изменение размера: %s",
}

var designZH = map[Key]string{
	KLblDesign:           "设计",
	KTipDesign:           "设计模式：在预览中点击图片并拖动其控制点来调整大小。Markdown 随之更改，算作一步撤销。",
	KDesignLockTip:       "已锁定：这张图片由模板生成。请编辑 Markdown 或模板来更改它。",
	KStatusDesignResized: "已调整图片大小。撤销可还原。",
	KDesignStale:         "预览绘制后演示文稿已更改：未调整任何内容。请在预览更新后重试。",
	KDesignUnsafe:        "按该尺寸，图片周围的文本会被读成别的意思：请手动编辑 Markdown。",
	KDesignUnsupported:   "渲染器忽略这张图片的该尺寸：请手动编辑 Markdown。",
	KDesignLocked:        "这张图片由模板生成：请编辑 Markdown 或模板。",
	KDesignBadSize:       "无法写出该尺寸：未调整任何内容。",
	KDesignNoTarget:      "这张图片已不在演示文稿中：未调整任何内容。",
	KDesignParse:         "演示文稿无法解析：请先修复列出的问题，再调整大小。",
	KDesignBadRequest:    "无法理解该操作：未调整任何内容。",
	KDesignWorkerError:   "无法规划尺寸调整：%s",
}

var designKO = map[Key]string{
	KLblDesign:           "디자인",
	KTipDesign:           "디자인 모드: 미리보기에서 이미지를 클릭하고 핸들을 끌어 크기를 조절합니다. Markdown이 따라 바뀌며, 실행 취소 한 단계로 처리됩니다.",
	KDesignLockTip:       "잠김: 템플릿이 만든 이미지입니다. 바꾸려면 Markdown이나 템플릿을 편집하세요.",
	KStatusDesignResized: "이미지 크기를 조절했습니다. 실행 취소로 되돌릴 수 있습니다.",
	KDesignStale:         "미리보기를 그린 뒤 프레젠테이션이 바뀌었습니다. 아무것도 조절하지 않았습니다. 미리보기가 따라온 뒤 다시 시도하세요.",
	KDesignUnsafe:        "그 크기로 하면 이미지 주변 텍스트가 다르게 읽힙니다. Markdown을 직접 편집하세요.",
	KDesignUnsupported:   "렌더러가 이 이미지에서 그 크기를 무시합니다. Markdown을 직접 편집하세요.",
	KDesignLocked:        "이 이미지는 템플릿이 만듭니다. Markdown이나 템플릿을 편집하세요.",
	KDesignBadSize:       "그 크기는 기록할 수 없습니다. 아무것도 조절하지 않았습니다.",
	KDesignNoTarget:      "그 이미지는 더 이상 프레젠테이션에 없습니다. 아무것도 조절하지 않았습니다.",
	KDesignParse:         "프레젠테이션을 해석할 수 없습니다. 나열된 문제를 고친 뒤 크기를 조절하세요.",
	KDesignBadRequest:    "동작을 이해하지 못했습니다. 아무것도 조절하지 않았습니다.",
	KDesignWorkerError:   "크기 조절을 계획하지 못했습니다: %s",
}

var designJA = map[Key]string{
	KLblDesign:           "デザイン",
	KTipDesign:           "デザインモード：プレビューで画像をクリックし、ハンドルをドラッグしてサイズを変えます。Markdown も変わり、元に戻す操作は 1 回で済みます。",
	KDesignLockTip:       "ロック中：この画像はテンプレートが作っています。変えるには Markdown かテンプレートを編集してください。",
	KStatusDesignResized: "画像のサイズを変えました。元に戻すで戻せます。",
	KDesignStale:         "プレビューを描いた後にスライドが変わりました。何も変更していません。プレビューが追いついてからもう一度お試しください。",
	KDesignUnsafe:        "そのサイズでは画像まわりのテキストの読まれ方が変わります。Markdown を手で編集してください。",
	KDesignUnsupported:   "この画像ではレンダラーがそのサイズを無視します。Markdown を手で編集してください。",
	KDesignLocked:        "この画像はテンプレートが作っています。Markdown かテンプレートを編集してください。",
	KDesignBadSize:       "そのサイズは書き込めません。何も変更していません。",
	KDesignNoTarget:      "その画像はもうスライドにありません。何も変更していません。",
	KDesignParse:         "スライドを解析できません。表示された問題を直してからサイズを変えてください。",
	KDesignBadRequest:    "操作を理解できませんでした。何も変更していません。",
	KDesignWorkerError:   "サイズ変更を計画できませんでした: %s",
}
