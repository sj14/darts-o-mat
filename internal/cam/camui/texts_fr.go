package camui

import (
	"strconv"
	"strings"
)

// textsFR are the French texts. Whatever isn't defined here comes from textsEN.
type textsFR struct{ textsEN }

func (textsFR) Number(f float64, digits int) string {
	return strings.Replace(strconv.FormatFloat(f, 'f', digits, 64), ".", ",", 1)
}

// French uses the singular for zero as well as one.
func pluralFR(n int, one, many string) string {
	if n == 0 || n == 1 {
		return one
	}
	return many
}

func (textsFR) NavCameras() string               { return "Caméras" }
func (textsFR) NavAddCamera() string             { return "Ajouter une caméra" }
func (textsFR) NavSettings() string              { return "Réglages" }
func (textsFR) NewVersion(version string) string { return "Version " + version + " disponible" }
func (textsFR) Back() string                     { return "Retour" }
func (textsFR) DetectionRunning(cameras int) string {
	return "La détection fonctionne avec " + strconv.Itoa(cameras) + " " + pluralFR(cameras, "caméra.", "caméras.")
}
func (textsFR) DetectionWaiting() string           { return "La détection attend une caméra calibrée." }
func (textsFR) DetectionStopped(err string) string { return "Détection arrêtée : " + err }
func (textsFR) DetectionOff() string               { return "La détection est désactivée." }
func (textsFR) TurnDetectionOff() string           { return "Désactiver la détection" }
func (textsFR) TurnDetectionOn() string            { return "Activer la détection" }
func (textsFR) ThrowsGoTo() string                 { return "Lancers envoyés à" }
func (textsFR) NotConnectedBefore() string {
	return "Aucune connexion à un serveur : les lancers détectés s’affichent uniquement ici. Dans "
}
func (textsFR) NotConnectedAfter() string {
	return ", saisissez l’adresse de darts-o-mat et le jeton caméra de la cible."
}
func (textsFR) NoCameras() string {
	return "Aucune caméra pour le moment. Ajoutez celles de votre cible avec « Ajouter une caméra », puis calibrez-les avec une cible vide."
}
func (textsFR) SlowJPEG() string {
	return "libjpeg-turbo n’est pas installé : darts-o-cam utilise environ trois fois plus de puissance de calcul pour les caméras. Installez-le avec le gestionnaire de logiciels de votre système (Debian/Raspberry Pi OS : libturbojpeg0, Ubuntu/Linux Mint : libturbojpeg, Fedora : turbojpeg, Arch : libjpeg-turbo), puis redémarrez darts-o-cam."
}
func (textsFR) CalibrateHintBefore() string { return "Calibrez chaque caméra une fois avec une" }
func (textsFR) EmptyBoard() string          { return "cible vide" }
func (textsFR) CalibrateHintAfter() string {
	return ". La grille de la cible se superposera à son image et la détection l’utilisera immédiatement."
}
func (textsFR) RefreshImages() string      { return "Actualiser les images" }
func (textsFR) Reconnect() string          { return "Reconnecter les caméras" }
func (textsFR) ReconnectHint() string      { return "Après avoir branché ou débranché une caméra." }
func (textsFR) ImageOf(name string) string { return "Image de " + name }
func (textsFR) PixelsPerMM() string        { return "Pixels par millimètre sur la cible" }
func (textsFR) Calibrated() string         { return "calibrée" }
func (textsFR) NotCalibrated() string      { return "non calibrée" }
func (textsFR) CalibratedForOtherSize(size string) string {
	return "Calibrée pour " + size + ", mais la caméra fournit maintenant une autre taille d’image. Calibrez-la à nouveau."
}
func (t textsFR) SmallFrames(size string) string {
	return "La caméra ne fournit que " + size + ", bien moins que la taille demandée. La connexion USB est souvent trop lente : branchez-la sur un autre port USB ou directement sur l’ordinateur, ou essayez un autre câble, puis cliquez sur « " + t.Reconnect() + " »."
}
func (textsFR) Recalibrate() string      { return "Recalibrer" }
func (textsFR) Calibrate() string        { return "Calibrer" }
func (textsFR) CheckGrid() string        { return "Vérifier la grille" }
func (textsFR) RefineOnly() string       { return "Affiner la calibration uniquement" }
func (textsFR) Remove() string           { return "Retirer" }
func (textsFR) LatestDetections() string { return "Dernières détections" }
func (textsFR) ConfigHint(dir string) string {
	return "La calibration et les réglages sont conservés sur cet ordinateur dans " + dir + " et fonctionnent avec n’importe quel serveur darts-o-mat."
}
func (textsFR) ProblemNotConnected() string { return "Non connectée." }
func (textsFR) ProblemMoved() string {
	return "L’image ne correspond plus à celle de la calibration. La caméra a peut-être bougé. Calibrez-la à nouveau."
}
func (textsFR) NoEvents() string {
	return "Aucune pour le moment. Les détections apparaîtront ici dès qu’un lancer sera repéré."
}
func (textsFR) DartsPulledOut() string { return "Fléchettes retirées" }
func (textsFR) NCameras(n int) string {
	return "(" + strconv.Itoa(n) + " " + pluralFR(n, "caméra", "caméras") + ")"
}
func (textsFR) NotReported(err string) string     { return "non enregistré : " + err }
func (textsFR) ReportedInGame(game string) string { return "enregistré dans la partie " + game }
func (textsFR) Sending() string                   { return "envoi en cours…" }
func (textsFR) Resending(err string) string       { return "nouvelle tentative : " + err }
func (textsFR) Miss() string                      { return "Raté" }
func (textsFR) DetectionTitle() string            { return "Détection" }
func (textsFR) UnlocatedNotice() string {
	return "Un changement a été détecté sans retrait de fléchettes, mais aucune caméra n’a localisé la fléchette sur la cible : elle compte comme un raté, sans position."
}
func (textsFR) Camera() string           { return "Caméra" }
func (textsFR) DistanceToCenter() string { return "Distance au centre" }
func (textsFR) Resolution() string       { return "Résolution (px/mm)" }
func (textsFR) Field() string            { return "Secteur" }
func (textsFR) Hidden() string           { return "(masquée)" }
func (textsFR) Result() string           { return "✕ Résultat" }
func (textsFR) EventExplanation() string {
	return "Limites : triple de 99 à 107 mm, double de 162 à 170 mm, bull jusqu’à 15,9 mm, bullseye jusqu’à 6,35 mm. Résolution : pixels par mm à cet endroit, vers le centre / le long de l’anneau. Le résultat combine séparément les distances au centre et les angles, chaque caméra étant pondérée par sa résolution dans cette direction : médiane pondérée à partir de trois caméras, moyenne pondérée avec deux (près du centre, par coordonnée). Si la pointe détectée se termine sur une fléchette précédente (« masquée »), cette caméra ne compte que si aucune autre ne voit la fléchette."
}
func (textsFR) Before() string                    { return "Avant" }
func (textsFR) After() string                     { return "Après" }
func (textsFR) RemoveTitle(name string) string    { return "Retirer " + name }
func (textsFR) RemoveQuestion(name string) string { return "Retirer " + name + " ?" }
func (textsFR) RemoveHint() string {
	return "La caméra et sa calibration seront retirées de cette cible. Vous pourrez l’ajouter et la calibrer à nouveau plus tard."
}
func (textsFR) Cancel() string                      { return "Annuler" }
func (textsFR) CalibrateTitle(name string) string   { return "Calibration : " + name }
func (textsFR) CalibrateHeading(name string) string { return "Calibrer " + name }
func (textsFR) ClickBefore() string                 { return "Cliquez à l’endroit où le fil entre" }
func (textsFR) And() string                         { return "et" }
func (textsFR) ClickAfter() string                  { return "croise le bord extérieur de l’anneau des doubles." }
func (textsFR) ClickHint() string {
	return "Un clic approximatif suffit, l’affinage corrigera l’écart. Si le point est masqué ou hors de l’image, passez-le."
}
func (textsFR) AllPointsDone() string { return "Tous les points sont renseignés." }
func (textsFR) PointsSet(points, min int) string {
	return strconv.Itoa(points) + " " + pluralFR(points, "point placé", "points placés") + ", au moins " + strconv.Itoa(min) + " nécessaires."
}
func (textsFR) Skip() string              { return "Passer" }
func (textsFR) FinishCalibration() string { return "Terminer : affiner et enregistrer" }
func (textsFR) StartOver() string         { return "Recommencer (nouvelle image)" }
func (textsFR) ClickImage() string        { return "Image de la caméra, cliquez ici" }
func (textsFR) ErrTooFewPoints(min int) string {
	return "Il faut au moins " + strconv.Itoa(min) + " points."
}
func (textsFR) ErrPointsDontFit() string { return "Les points ne correspondent pas. Recommencez." }
func (textsFR) ErrRefine(err error) string {
	return "L’affinage de la calibration a échoué (" + err.Error() + "). La cible est-elle vide et bien visible ?"
}
func (textsFR) AutoTap() string {
	return "Cliquez une fois dans l’anneau extérieur étroit (le double) du secteur 20."
}
func (textsFR) AutoTapHint() string {
	return "La cible doit être vide. Cliquez n’importe où dans cette portion d’anneau ; le reste est repéré automatiquement."
}
func (textsFR) ByHand() string { return "Placer les intersections des fils à la main" }
func (textsFR) ErrAutoFailed() string {
	return "La cible n’a pas été trouvée automatiquement à partir de ce clic. Placez les intersections des fils à la main, ou recommencez en cliquant dans le double 20."
}
func (textsFR) CheckTitle(name string) string   { return "Vérifier la grille : " + name }
func (textsFR) CheckHeading(name string) string { return "Vérifier la grille de " + name }
func (textsFR) GridWrongTitle() string          { return "La grille ne correspond pas à la cible :" }
func (textsFR) GridWrong(found, searched int) string {
	return "seuls " + strconv.Itoa(found) + " bords et fils sur " + strconv.Itoa(searched) + " se trouvent à l’endroit attendu."
}
func (textsFR) GridWrongHint() string {
	return "Il s’agit souvent d’une confusion entre deux fils pendant la calibration, par exemple 1/18 au lieu de 20/1. Vérifiez les numéros (à l’envers pour certaines caméras) et calibrez à nouveau. Aidez-vous des couleurs : le double 20 est rouge, le double 1 est vert."
}
func (textsFR) CheckExplanation() string {
	return "Recherche sur l’image actuelle : les bords des anneaux colorés et les fils entre les numéros. Le bleu représente la grille de calibration ; les points indiquent les bords et fils trouvés. Si les lignes bleues suivent les vrais fils et que presque tous les points sont verts, la calibration est correcte."
}
func (textsFR) FurtherOff() string             { return "plus éloigné" }
func (textsFR) Discarded() string              { return "écarté (par ex. une fléchette devant)" }
func (textsFR) MeanDeviation(px string) string { return "écart moyen " + px + " px" }
func (textsFR) OnlyACheck() string {
	return "Ceci est une simple vérification : rien n’est enregistré. Les fléchettes présentes entraînent le rejet de certains points ; c’est normal."
}
func (textsFR) FoundFeatures() string { return "Bords et fils trouvés" }
func (textsFR) DevicesHint() string {
	return "Toutes les caméras de cet ordinateur. Ajoutez celles qui regardent la cible, puis calibrez-les. darts-o-cam distingue les caméras identiques par leur image de la cible, et non par leur port USB : vous pouvez les changer de port."
}
func (textsFR) TakeNewImages() string { return "Prendre de nouvelles images" }
func (textsFR) WhichIsWhich() string {
	return "Comment les distinguer ? Placez une main devant une caméra et prenez de nouvelles images."
}
func (textsFR) NoDevices() string {
	return "Aucune caméra trouvée. Est-elle branchée et darts-o-cam a-t-il l’autorisation de l’utiliser ?"
}
func (textsFR) ImageUnavailable(name string) string { return "Image de " + name + " (indisponible)" }
func (textsFR) OnBoardAs(name string) string        { return "sur la cible sous le nom " + name }
func (textsFR) AddDevice() string                   { return "Ajouter" }
func (textsFR) ErrAddCamera(err string) string      { return "Impossible d’ajouter la caméra : " + err }
func (textsFR) ErrDeviceInUse(camera string) string {
	return "Cette caméra est déjà associée à une cible sous le nom " + camera + "."
}

func (textsFR) Saved() string { return "Enregistré et appliqué." }
func (textsFR) ServerHint() string {
	return "Dans darts-o-mat, créez votre cible dans « Cibles », puis un jeton caméra. Les lancers détectés seront inscrits dans la partie en cours sur cette cible."
}
func (textsFR) Server() string      { return "Serveur" }
func (textsFR) CameraToken() string { return "Jeton caméra" }
func (textsFR) Board() string       { return "Cible" }
func (textsFR) Boards() string      { return "Cibles" }
func (textsFR) BoardName() string   { return "Nom de la cible" }
func (textsFR) AddBoard() string    { return "Ajouter une cible" }
func (textsFR) RemoveBoard() string { return "Retirer la cible" }
func (textsFR) ErrBoardHasCameras(board string) string {
	return board + " a encore des caméras. Retirez-les avant de retirer la cible."
}
func (textsFR) ErrLastBoard() string { return "La dernière cible ne peut pas être retirée." }
func (textsFR) FrameSize() string    { return "Taille d’image demandée" }
func (textsFR) FrameSizeHint() string {
	return "Chaque caméra utilise le mode le plus proche de cette taille. La taille réelle figure sur sa fiche. Les caméras seront reconnectées. Une calibration n’est valable que pour la taille d’image utilisée lors de sa création."
}
func (textsFR) FPS() string { return "Images par seconde" }
func (textsFR) FPSHint() string {
	return "Nombre d’images analysées par seconde. Une valeur plus élevée accélère la réaction, mais demande plus de puissance de calcul."
}
func (textsFR) Advanced() string { return "Détection (avancé)" }
func (textsFR) AdvancedHint() string {
	return "Les dimensions sont en millimètres sur la cible. darts-o-cam les convertit en pixels pour chaque caméra selon sa résolution et sa distance. Les valeurs par défaut proviennent d’une cible avec trois caméras en 1280 × 720."
}
func (textsFR) Defaults() string       { return "Valeurs par défaut" }
func (textsFR) Save() string           { return "Enregistrer" }
func (textsFR) ErrNoBoardName() string { return "Donnez un nom à la cible." }
func (textsFR) ErrBoardNameTaken(name string) string {
	return "Une autre cible s’appelle déjà « " + name + " ». Choisissez un autre nom."
}
func (textsFR) ErrServerAddress() string {
	return "Saisissez l’adresse de darts-o-mat avec http:// ou https://, par exemple http://192.168.1.10:3000."
}
func (textsFR) ErrFrameSettings() string {
	return "Choisissez une taille d’image et une cadence de 1 à 60 images par seconde."
}
func (textsFR) ErrColorDifference() string {
	return "Les différences de couleur doivent être d’au moins 1."
}
func (textsFR) ErrWeakAboveStrong() string {
	return "La différence de couleur faible ne doit pas dépasser la différence de couleur principale."
}
func (textsFR) ErrDetectionSizes() string {
	return "Une dimension de détection est hors limites : aucune ne doit être négative et le rapport longueur / largeur doit être d’au moins 1."
}
func (textsFR) ErrTipShift(max string) string {
	return "La pointe peut être reculée de " + max + " mm au maximum."
}
func (textsFR) ErrMotionSettings() string {
	return "Un réglage de mouvement est hors limites : les valeurs doivent être supérieures à 0 et le seuil de retrait supérieur au seuil de mouvement."
}
func (textsFR) LengthToWidth() string { return "longueur / largeur" }
func (textsFR) Frames() string        { return "images" }
func (textsFR) DiffThreshold() string { return "Différence de couleur" }
func (textsFR) DiffThresholdHint() string {
	return "À partir de cette différence, un pixel est considéré comme modifié."
}
func (textsFR) WeakThreshold() string { return "Différence de couleur faible" }
func (textsFR) WeakThresholdHint() string {
	return "Ne compte qu’à côté des pixels fortement modifiés, pour conserver la fine pointe de la fléchette."
}
func (textsFR) Blur() string     { return "Flou" }
func (textsFR) BlurHint() string { return "Rayon du lissage pour réduire le bruit de l’image." }
func (textsFR) MinArea() string  { return "Taille minimale d’une fléchette" }
func (textsFR) MinAreaHint() string {
	return "Un changement plus petit n’est pas considéré comme une fléchette."
}
func (textsFR) MinSpeck() string      { return "Plus petite tache" }
func (textsFR) MinSpeckHint() string  { return "Les taches plus petites sont ignorées comme du bruit." }
func (textsFR) MinElongation() string { return "Allongement minimal" }
func (textsFR) MinElongationHint() string {
	return "Allongement minimal de la partie inférieure de la fléchette, ou du morceau entier."
}
func (textsFR) Gap() string { return "Relier les morceaux" }
func (textsFR) GapHint() string {
	return "Les morceaux séparés de deux fois cette distance au maximum sont regroupés, par exemple un corps visible en pointillés devant des secteurs noirs."
}
func (textsFR) AxisDistance() string { return "Distance à l’axe" }
func (textsFR) AxisDistanceHint() string {
	return "Les morceaux à cette distance de l’axe appartiennent à la fléchette, par exemple l’ailette."
}
func (textsFR) TipShift() string { return "Reculer la pointe" }
func (textsFR) TipShiftHint() string {
	return "La pointe détectée est reculée de cette distance le long de la fléchette : le changement dans l’image dépasse souvent un peu la vraie pointe à cause de son ombre."
}
func (textsFR) SampleStep() string { return "Mouvement : espacement des pixels comparés" }
func (textsFR) SampleStepHint() string {
	return "Pour détecter le mouvement, seuls les pixels espacés de cette distance sont comparés."
}
func (textsFR) MotionThreshold() string { return "Mouvement : différence de couleur" }
func (textsFR) MotionThresholdHint() string {
	return "À partir de cette différence, un pixel comparé est considéré comme ayant bougé."
}
func (textsFR) MotionArea() string { return "Seuil de mouvement" }
func (textsFR) MotionAreaHint() string {
	return "Surface qui doit changer pour considérer la cible en mouvement."
}
func (textsFR) StableFrames() string { return "Images stables" }
func (textsFR) StableFramesHint() string {
	return "Nombre d’images sans mouvement à attendre avant d’analyser le changement."
}
func (textsFR) TakeoutArea() string { return "Seuil de retrait" }
func (textsFR) TakeoutAreaHint() string {
	return "Au-delà de cette surface modifiée, le changement est attribué à une main ou au retrait des fléchettes."
}
func (textsFR) TraceTitle() string { return "Détection en détail" }
func (textsFR) TraceHint() string {
	return "Recalculée à partir des images enregistrées avec la calibration et les réglages actuels. Les fléchettes précédentes de la volée sont également détectées à nouveau. Cliquez sur une image pour la voir en entier."
}
func (textsFR) LegendSeed() string      { return "corps et pointe" }
func (textsFR) LegendArea() string      { return "reste de la fléchette (par ex. ailette)" }
func (textsFR) LegendPiece() string     { return "morceau modifié hors de la fléchette" }
func (textsFR) LegendChanged() string   { return "tache modifiée" }
func (textsFR) LegendEarlier() string   { return "fléchettes précédentes" }
func (textsFR) LegendFirstAxis() string { return "axe de la moitié inférieure" }
func (textsFR) LegendAxis() string      { return "axe près de la pointe" }
func (textsFR) LegendTipEnd() string    { return "extrémité servant au calcul de la pointe" }
func (textsFR) LegendTip() string       { return "pointe" }
func (textsFR) TraceChanged(pixels, pieces int) string {
	return strconv.Itoa(pixels) + " " + pluralFR(pixels, "pixel modifié", "pixels modifiés") + ", " + strconv.Itoa(pieces) + " " + pluralFR(pieces, "morceau", "morceaux")
}
func (textsFR) TraceDart(seed, area int, elongation string) string {
	return "corps et pointe " + strconv.Itoa(seed) + " px (longueur / largeur " + elongation + "), fléchette entière " + strconv.Itoa(area) + " px"
}
func (textsFR) TraceRetried() string {
	return "forme initiale différente d’une fléchette : recalcul sans les fléchettes précédentes"
}
func (textsFR) TraceNoDart(err string) string { return "aucune fléchette : " + err }
func (textsFR) WholeImage() string            { return "Image entière" }
