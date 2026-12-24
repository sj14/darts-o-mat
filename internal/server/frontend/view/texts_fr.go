package view

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// textsFR are the French texts. Whatever isn't defined here comes from textsEN.
type textsFR struct{ textsEN }

func (textsFR) Decimal(f float64) string {
	return strings.Replace(strconv.FormatFloat(f, 'f', 1, 64), ".", ",", 1)
}
func (textsFR) Percent(ratio float64) string { return strconv.Itoa(int(math.Round(ratio*100))) + " %" }
func (textsFR) Date(t time.Time) string      { return t.Local().Format("02/01/2006") }

// French uses the singular for zero as well as one.
func pluralFR(n int, one, many string) string {
	if n == 0 || n == 1 {
		return one
	}
	return many
}

func (textsFR) NavStats() string    { return "Statistiques" }
func (textsFR) NavFriends() string  { return "Amis" }
func (textsFR) NavBoards() string   { return "Cibles" }
func (textsFR) NavSettings() string { return "Réglages" }
func (textsFR) AccentColor() string { return "Couleur personnelle" }
func (textsFR) AccentColorHint() string {
	return "Votre couleur sur la page de jeu, par exemple pour le cadre de votre fiche quand c’est votre tour. Sans choix de votre part, elle dépend de votre nom."
}
func (textsFR) ColorAuto() string { return "D’après mon nom" }
func (textsFR) ColorName(color string) string {
	if name, ok := map[string]string{"green": "Vert", "red": "Rouge", "sky": "Bleu ciel", "violet": "Violet", "pink": "Rose", "orange": "Orange"}[color]; ok {
		return name
	}
	return color
}
func (textsFR) Logout() string          { return "Se déconnecter" }
func (textsFR) Language() string        { return "Langue" }
func (textsFR) SoundOn() string         { return "🔊 Son activé" }
func (textsFR) SoundOff() string        { return "🔇 Son désactivé" }
func (textsFR) SoundBlocked() string    { return "🔈 Cliquer pour activer le son" }
func (textsFR) AroundTheClock() string  { return "Tour de l’horloge" }
func (textsFR) FreeThrow() string       { return "Lancer libre" }
func (textsFR) WithBull() string        { return " avec le bull" }
func (textsFR) MultiplierSkips() string { return ", sauts sur doubles et triples" }
func (textsFR) FirstToSets(sets, legs int) string {
	return "Premier à " + strconv.Itoa(sets) + " " + pluralFR(sets, "set", "sets") + " de " + strconv.Itoa(legs) + " " + pluralFR(legs, "manche", "manches")
}
func (textsFR) ToTournament() string  { return "Voir le tournoi" }
func (textsFR) Rematch() string       { return "Revanche" }
func (textsFR) ToRematch() string     { return "Voir la revanche" }
func (textsFR) BullOff() string       { return "Tir au bull" }
func (textsFR) LegN(n int) string     { return "Manche " + strconv.Itoa(n) }
func (textsFR) RoundN(n int) string   { return "Tour " + strconv.Itoa(n) }
func (textsFR) InvitedToGame() string { return "Vous êtes invité à cette partie." }
func (textsFR) Accept() string        { return "Accepter" }
func (textsFR) Decline() string       { return "Refuser" }
func (textsFR) GuestMark() string     { return "(invité)" }
func (textsFR) Accepted() string      { return "accepté" }
func (textsFR) Invited() string       { return "invité" }
func (textsFR) Uninvite() string      { return "Retirer l’invitation" }
func (textsFR) AbortGame() string     { return "Abandonner la partie" }
func (textsFR) EndGame() string       { return "Terminer" }
func (textsFR) EndGameConfirm() string {
	return "Terminer le lancer libre ? Vos fléchettes restent dans votre carte des impacts."
}
func (textsFR) GameEnded() string   { return "Lancer libre terminé" }
func (textsFR) StatusEnded() string { return "terminé" }
func (textsFR) BoardInUse() string  { return "utilisée, l’autre partie perdra cette cible" }
func (textsFR) LandingLead() string {
	return "Un compteur de fléchettes gratuit et open source, à héberger chez vous. Saisissez vos lancers ou laissez les caméras les détecter : le score est calculé pour vous."
}
func (textsFR) LandingFeatureTitle(i int) string {
	return [...]string{"Chez vous", "Gratuit et open source", "Score automatique", "Jouez ensemble"}[i%4]
}
func (textsFR) LandingFeatureText(i int) string {
	return [...]string{
		"Un programme ou un conteneur, avec SQLite pour la maison ou PostgreSQL pour davantage de joueurs. Vos parties et vos données restent chez vous.",
		"Sous licence AGPL-3.0. Aucun abonnement, aucun compte auprès d’un service tiers.",
		"darts-o-cam détecte les fléchettes avec des caméras abordables autour de la cible et les inscrit dans la partie en cours.",
		"X01, tour de l’horloge, Cricket et entraînement par secteurs, manches et sets, tournois à élimination directe ou toutes rondes, amis, invités, adversaires virtuels pour s’entraîner et statistiques.",
	}[i%4]
}
func (textsFR) ProjectPage() string { return "Téléchargements" }
func (textsFR) ProjectPageHint() string {
	return "La page du projet propose darts-o-cam pour l’ordinateur des caméras, le serveur et les instructions."
}
func (textsFR) About() string   { return "À propos de darts-o-mat" }
func (textsFR) Imprint() string { return "Mentions légales" }
func (textsFR) Privacy() string { return "Confidentialité" }
func (textsFR) PageHint() string {
	return "Texte brut, avec conservation des sauts de ligne. Le pied de chaque page y donne accès, même sans connexion. Sans texte, la page indique qu’aucun contenu n’a encore été ajouté."
}
func (textsFR) NoImprint() string { return "Ce serveur n’a pas encore de mentions légales." }
func (textsFR) NoPrivacy() string {
	return "Ce serveur n’a pas encore de politique de confidentialité."
}
func (textsFR) SavePage() string { return "Enregistrer" }
func (textsFR) ShowPage() string { return "Voir la page" }
func (textsFR) Saved() string    { return "Enregistré." }
func (textsFR) ErrPageTooLong(max int) string {
	return "Le texte est trop long : " + strconv.Itoa(max) + " caractères au maximum."
}
func (textsFR) AdminHint() string {
	return "Réglages de ce serveur pour toutes les personnes qui l’utilisent. Le premier compte inscrit est administrateur. Les administrateurs peuvent attribuer ce rôle à d’autres comptes."
}
func (textsFR) AdminLinkHint() string {
	return "Vous administrez ce serveur : vous ouvrez et fermez les inscriptions, rédigez les mentions légales et la politique de confidentialité et choisissez les autres administrateurs."
}
func (textsFR) OpenAdmin() string         { return "Ouvrir l’administration" }
func (textsFR) RegistrationTitle() string { return "Inscriptions" }
func (textsFR) RegistrationIsOpen() string {
	return "Les inscriptions sont ouvertes : toute personne ayant accès à ce serveur peut créer un compte."
}
func (textsFR) RegistrationIsClosed() string {
	return "Les inscriptions sont fermées : aucun nouveau compte ne peut être créé."
}
func (textsFR) SiteStatsTitle() string { return "Statistiques" }
func (textsFR) SiteStatsHint(days int) string {
	return "Calculées à partir des données de ce serveur. Les parties comptent une fois leur résultat définitif. Les fléchettes comptent dans les parties commencées au cours des " + strconv.Itoa(days) + " derniers jours, y compris les parties en cours ou abandonnées."
}
func (textsFR) ActiveAccounts(days int) string {
	return "Comptes actifs au cours des " + strconv.Itoa(days) + " derniers jours"
}
func (textsFR) NewAccounts(days int) string {
	return "Nouveaux comptes au cours des " + strconv.Itoa(days) + " derniers jours"
}
func (textsFR) DisabledAccounts() string { return "Comptes désactivés" }
func (textsFR) CameraBoards() string     { return "Cibles avec caméra" }
func (textsFR) UsedBoards(days int) string {
	return "Cibles utilisées au cours des " + strconv.Itoa(days) + " derniers jours"
}
func (textsFR) RunningGames() string { return "Parties en cours" }
func (textsFR) CompletedGames(days int) string {
	return "Parties terminées au cours des " + strconv.Itoa(days) + " derniers jours"
}
func (textsFR) AbortedGames() string                { return "Parties abandonnées" }
func (textsFR) CompletedOfMode(mode string) string  { return "Parties terminées : " + mode }
func (textsFR) RunningCompletedTournaments() string { return "Tournois en cours / terminés" }
func (textsFR) CameraDarts() string                 { return "Dont détectées par caméra" }
func (textsFR) RecentDarts(days int) string         { return "Fléchettes, " + strconv.Itoa(days) + " jours" }
func (textsFR) AccountsTitle() string               { return "Comptes" }
func (textsFR) AccountsHint(limit int) string {
	return "Les " + strconv.Itoa(limit) + " comptes les plus récents. Recherchez les autres par identifiant ou adresse e-mail. Un compte désactivé ne peut plus se connecter, mais ses parties et ses cibles restent. Pour désactiver ou supprimer un administrateur, retirez-lui d’abord ce rôle."
}
func (textsFR) SearchAccounts() string { return "Identifiant ou adresse e-mail" }
func (textsFR) Search() string         { return "Rechercher" }
func (textsFR) MoreAccounts(limit int) string {
	return "Seuls les " + strconv.Itoa(limit) + " premiers sont affichés. Précisez votre recherche pour trouver les autres."
}
func (textsFR) NoAccounts() string            { return "Aucun compte trouvé." }
func (textsFR) Registered(date string) string { return "inscription : " + date }
func (textsFR) LastSeen(date string) string   { return "dernière activité : " + date }
func (textsFR) NeverSeen() string             { return "aucune activité" }
func (textsFR) AdminBadge() string            { return "Administrateur" }
func (textsFR) DisabledBadge() string         { return "Désactivé" }
func (textsFR) DisableAccount() string        { return "Désactiver" }
func (textsFR) EnableAccount() string         { return "Activer" }
func (textsFR) DeleteOtherAccountConfirm(username string) string {
	return "Supprimer le compte « " + username + " » ? Il quittera ses parties en cours et apparaîtra comme « Joueur supprimé » dans les parties conservées. Cette action est irréversible."
}
func (textsFR) ErrAdminAccount() string {
	return "Les administrateurs ne peuvent être ni désactivés ni supprimés ici. Retirez-leur d’abord ce rôle."
}
func (textsFR) ErrAccountDisabled() string {
	return "Ce compte est désactivé. Contactez l’administrateur de ce serveur."
}
func (textsFR) CaptchaOn() string {
	return "L’inscription demande de vérifier que le visiteur est une personne (Cloudflare Turnstile)."
}
func (textsFR) CaptchaTurnedOff() string {
	return "Cloudflare Turnstile est configuré mais désactivé : l’inscription ne vérifie pas que le visiteur est une personne."
}
func (textsFR) CaptchaOff() string {
	return "L’inscription ne vérifie pas que le visiteur est une personne. Les options de démarrage du serveur permettent d’activer Cloudflare Turnstile."
}
func (textsFR) TurnCaptchaOn() string     { return "Activer la vérification" }
func (textsFR) TurnCaptchaOff() string    { return "Désactiver la vérification" }
func (textsFR) OpenRegistration() string  { return "Ouvrir les inscriptions" }
func (textsFR) CloseRegistration() string { return "Fermer les inscriptions" }
func (textsFR) AdminsTitle() string       { return "Administrateurs" }
func (textsFR) AdminsHint() string {
	return "Chaque administrateur peut tout modifier sur cette page, attribuer le rôle d’administrateur à d’autres comptes et le retirer, y compris à d’autres administrateurs. Le dernier administrateur doit conserver son rôle."
}
func (textsFR) MakeAdmin() string   { return "Nommer administrateur" }
func (textsFR) RemoveAdmin() string { return "Retirer le rôle d’administrateur" }
func (textsFR) RemoveAdminConfirm(username string) string {
	return "Retirer le rôle d’administrateur à « " + username + " » ?"
}

func (textsFR) OpenGames() string   { return "Parties ouvertes" }
func (textsFR) NoOpenGames() string { return "Aucune partie ne cherche de joueurs actuellement." }
func (textsFR) PlayersOfSeats(players, seats int) string {
	return strconv.Itoa(players) + " / " + strconv.Itoa(seats) + " joueurs"
}
func (textsFR) FormAverage(average string) string { return "moy. " + average }
func (textsFR) FormHitRate(rate string) string    { return rate + " de réussite" }
func (textsFR) NewPlayer() string                 { return "nouveau" }
func (textsFR) JoinLobby() string                 { return "Rejoindre" }
func (textsFR) LobbiesHint() string {
	return "Parties et tournois qui cherchent des joueurs. Filtrez la liste pour trouver ce qui vous convient et rejoignez : le jeu commence dès que toutes les places sont prises."
}
func (textsFR) LobbiesShown(shown, total int) string {
	return strconv.Itoa(shown) + " / " + strconv.Itoa(total) + " parties ouvertes"
}
func (textsFR) NoMatchingGames() string     { return "Aucune partie ouverte ne correspond à ces filtres." }
func (textsFR) WaitingMinutes(n int) string { return "en attente depuis " + strconv.Itoa(n) + " min" }
func (textsFR) WaitingHours(n int) string   { return "en attente depuis " + strconv.Itoa(n) + " h" }
func (textsFR) WaitingDays(n int) string {
	return "en attente depuis " + strconv.Itoa(n) + " " + pluralFR(n, "jour", "jours")
}
func (textsFR) GameMode() string       { return "Mode de jeu" }
func (textsFR) FilterAny() string      { return "Tous" }
func (textsFR) FilterYes() string      { return "Oui" }
func (textsFR) FilterNo() string       { return "Non" }
func (textsFR) FilterReset() string    { return "Réinitialiser les filtres" }
func (textsFR) Strangers() string      { return "Joueurs inconnus" }
func (textsFR) AllowStrangers() string { return "Autoriser les joueurs inconnus" }
func (textsFR) StrangerSeats() string  { return "Nombre total de joueurs" }
func (textsFR) StrangersHint() string {
	return "La partie apparaît dans la liste des parties ouvertes tant qu’un de ses joueurs est en ligne et commence quand toutes les places sont prises. Un temps par volée est obligatoire. Un tournoi nécessite au moins 3 joueurs."
}
func (textsFR) WaitingForSeats(n int) string {
	return "En attente de " + strconv.Itoa(n) + " " + pluralFR(n, "joueur supplémentaire.", "joueurs supplémentaires.")
}
func (textsFR) ErrNoSeat() string { return "Il n’y a plus de place libre." }
func (textsFR) ErrOpenWithoutTurnLimit() string {
	return "Une partie ouverte aux inconnus nécessite un temps par volée pour qu’un joueur absent ne bloque pas la partie."
}
func (textsFR) DeletedPlayer() string { return "Joueur supprimé" }
func (textsFR) DeleteGuest() string   { return "Supprimer" }
func (textsFR) DeleteGuestConfirm(name string) string {
	return "Supprimer l’invité " + name + " ? Ses parties restent, avec la mention « Joueur supprimé »."
}
func (textsFR) ErrGuestBusy() string {
	return "Cet invité participe à une partie ou un tournoi en cours. Terminez ou abandonnez d’abord le jeu."
}
func (textsFR) DeleteAccountTitle() string { return "Supprimer le compte" }
func (textsFR) DeleteAccountHint() string {
	return "Supprime votre accès, vos liens d’amitié, vos cibles et vos invités. Vos parties et tournois en cours sont abandonnés ; vous quittez ceux des autres. Les parties terminées restent pour les autres joueurs, avec la mention « Joueur supprimé » à votre place. Cette action est irréversible."
}
func (textsFR) DeleteAccountButton() string { return "Supprimer mon compte" }
func (textsFR) DeleteAccountConfirm() string {
	return "Vraiment supprimer votre compte ? Cette action est irréversible."
}
func (textsFR) ErrWrongPassword() string    { return "Le mot de passe est incorrect." }
func (textsFR) ChangePasswordTitle() string { return "Mot de passe" }
func (textsFR) ChangePasswordHint() string {
	return "Saisissez votre mot de passe actuel et un nouveau d’au moins 8 caractères. Vous restez connecté ici ; vos autres sessions seront déconnectées."
}
func (textsFR) CurrentPassword() string      { return "Mot de passe actuel" }
func (textsFR) NewPassword() string          { return "Nouveau mot de passe" }
func (textsFR) ChangePasswordButton() string { return "Changer le mot de passe" }
func (textsFR) PasswordChanged() string      { return "Votre mot de passe a été modifié." }
func (textsFR) ErrInvalidPassword() string {
	return "Le mot de passe doit comporter entre 8 et 72 caractères."
}
func (textsFR) ErrTooManyGuests(max int) string {
	return "Vous pouvez avoir au maximum " + strconv.Itoa(max) + " invités. Supprimez ceux dont vous n’avez plus besoin dans « Réglages »."
}
func (textsFR) ErrTooManyFriends(max int) string {
	return "Vous pouvez avoir au maximum " + strconv.Itoa(max) + " amis, demandes envoyées comprises. Retirez d’abord un ami ou une demande."
}
func (textsFR) ErrLastAdmin() string {
	return "Vous êtes le seul administrateur de ce serveur. Vous ne pouvez donc pas supprimer votre compte ni renoncer à ce rôle. Nommez d’abord un autre administrateur dans « Administration »."
}
func (textsFR) LeaveGame() string { return "Quitter la partie" }
func (textsFR) LeaveGameConfirm() string {
	return "Vraiment quitter la partie ? Les autres continuent sans vous."
}
func (textsFR) PlayerLeft() string { return "a quitté" }
func (textsFR) YouLeft() string {
	return "Vous avez quitté cette partie. Vous pouvez encore la consulter."
}
func (textsFR) CamerasMissing(board string, watching, cameras int) string {
	if watching == 0 {
		return "Les caméras de la cible « " + board + " » ne détectent pas les fléchettes : saisissez-les à la main ou consultez darts-o-cam."
	}
	return "Caméras détectant les fléchettes sur la cible « " + board + " » : " + strconv.Itoa(watching) + " sur " + strconv.Itoa(cameras) + ". Consultez darts-o-cam."
}
func (textsFR) SmallFrames(board, camera string, width, height int) string {
	return "La caméra « " + camera + " » de la cible « " + board + " » ne fournit que " + strconv.Itoa(width) + "×" + strconv.Itoa(height) + " pixels, ce qui gêne la détection. La connexion USB est souvent en cause : essayez un autre port USB ou câble, puis reconnectez les caméras dans darts-o-cam."
}
func (textsFR) GridMismatch(board, camera string) string {
	return "La calibration de la caméra « " + camera + " » de la cible « " + board + " » ne correspond plus à la cible. La caméra a peut-être bougé : calibrez-la à nouveau dans darts-o-cam."
}
func (textsFR) BoardWarning(board string) string {
	return "darts-o-cam signale un problème sur la cible « " + board + " » : consultez darts-o-cam."
}
func (textsFR) ErrCantLeave() string { return "Vous ne pouvez pas quitter cette partie." }

func (textsFR) EnterDart() string     { return "Saisir une fléchette" }
func (textsFR) HideKeypad() string    { return "Masquer le clavier" }
func (textsFR) ShowKeypad() string    { return "Afficher le clavier" }
func (textsFR) ShowDartboard() string { return "Afficher la cible" }
func (textsFR) PlayOnBoard() string   { return "Jouer sur cette cible" }
func (textsFR) RemoveBoard() string   { return "Sans cible : saisir les fléchettes à la main" }
func (textsFR) RemoveBoardConfirm() string {
	return "Détacher vos joueurs de la cible ? Vous saisirez désormais leurs fléchettes à la main, par exemple si la cible est en panne."
}
func (textsFR) BoardInUseConfirm() string {
	return "Une autre partie utilise cette cible. L’affecter à cette partie ? L’autre partie continuera sans cible."
}
func (textsFR) AbortGameConfirm() string {
	return "Vraiment abandonner la partie ? Elle ne comptera pas dans les statistiques."
}
func (textsFR) WinsGame(name string) string   { return "🏆 " + name + " gagne !" }
func (textsFR) Duration(clock string) string  { return "Durée " + clock }
func (textsFR) NewGame() string               { return "Nouvelle partie" }
func (textsFR) GameAborted() string           { return "Partie abandonnée" }
func (textsFR) CheckoutSuggestion() string    { return "Combinaison pour finir" }
func (textsFR) Checkout() string              { return "Finition" }
func (textsFR) PullDarts() string             { return "Retirez les fléchettes" }
func (textsFR) ThenSet(n int) string          { return "Le set " + strconv.Itoa(n) + " commencera ensuite." }
func (textsFR) ThenLeg(n int) string          { return "La manche " + strconv.Itoa(n) + " commencera ensuite." }
func (textsFR) ThenPlayer(name string) string { return "Ce sera ensuite au tour de " + name + "." }
func (textsFR) CameraSeesTakeout() string     { return "La caméra détecte automatiquement le retrait." }
func (textsFR) DartsPulled() string           { return "Fléchettes retirées" }
func (textsFR) UndoLastDart() string          { return "↶ Annuler la dernière fléchette" }
func (textsFR) Starts(name string) string     { return name + " commence !" }
func (textsFR) SetTo(name string) string      { return "Set remporté par " + name + " !" }
func (textsFR) LegTo(name string) string      { return "Manche remportée par " + name + " !" }
func (textsFR) Busted() string                { return "volée annulée" }
func (textsFR) Win() string                   { return "Victoire" }
func (textsFR) ToThrow() string               { return "au lancer" }
func (textsFR) Next() string                  { return "suivant" }
func (textsFR) SetsWon(n int) string {
	return strconv.Itoa(n) + " " + pluralFR(n, "set gagné", "sets gagnés")
}
func (textsFR) LegsWon(n int) string {
	return strconv.Itoa(n) + " " + pluralFR(n, "manche gagnée", "manches gagnées")
}
func (textsFR) Remaining() string               { return "Reste" }
func (textsFR) Average3() string                { return "Moy. 3 fléchettes" }
func (textsFR) AverageHint() string             { return "Points pour 3 fléchettes" }
func (textsFR) Target() string                  { return "Objectif" }
func (textsFR) HitRate() string                 { return "Taux de réussite" }
func (textsFR) Multiplier() string              { return "Multiplicateur" }
func (textsFR) Single() string                  { return "Simple" }
func (textsFR) Dartboard() string               { return "Cible" }
func (textsFR) Miss() string                    { return "Raté" }
func (textsFR) Hit() string                     { return "Touché" }
func (textsFR) OtherNumber() string             { return "Saisir un autre numéro" }
func (textsFR) Correct() string                 { return "Corriger" }
func (textsFR) CorrectDart() string             { return "Corriger la fléchette :" }
func (textsFR) DartBy(dart, name string) string { return dart + " par " + name }
func (textsFR) CorrectHint() string {
	return "Choisissez le secteur réellement touché : les points, le score restant et les statistiques seront recalculés."
}
func (textsFR) Cancel() string { return "Annuler" }
func (textsFR) BullOffRule(name string) string {
	return name + " vise le bull. Le plus proche commence ; en cas d’égalité, les joueurs concernés relancent."
}
func (textsFR) BullOffAgain() string         { return "Départage au bull" }
func (textsFR) BullOffTie() string           { return "Égalité ! Qui était le plus proche ? Sinon, relancez." }
func (textsFR) WasCloser(name string) string { return name + " était le plus proche" }
func (textsFR) History() string              { return "Historique" }
func (textsFR) Live() string                 { return "En direct" }
func (textsFR) OlderVisits() string          { return "Plus anciennes" }
func (textsFR) NewerVisits() string          { return "Plus récentes" }
func (textsFR) Statistics() string           { return "Statistiques" }
func (textsFR) Player() string               { return "Joueur" }
func (textsFR) Round() string                { return "Tour" }
func (textsFR) Darts() string                { return "Fléchettes" }
func (textsFR) Highest() string              { return "Maximum" }
func (textsFR) Hits() string                 { return "Réussites" }
func (textsFR) Finished() string             { return "✓ terminé" }
func (textsFR) ErrInput() string             { return "Saisie incorrecte." }
func (textsFR) ErrTripleBull() string        { return "Le triple bull n’existe pas." }
func (textsFR) ErrNoSuchField() string       { return "Ce secteur n’existe pas." }
func (textsFR) ErrChangesThrowers() string {
	return "Cette correction changerait l’auteur des lancers suivants, par exemple en annulant une volée en cours. Annulez plutôt les fléchettes suivantes et saisissez-les à nouveau."
}
func (textsFR) ErrEndsEarlier() string {
	return "Avec cette correction, la partie se serait terminée avant les lancers suivants. Annulez plutôt ces lancers."
}
func (textsFR) ErrNoBullOffTie() string {
	return "Aucun joueur n’est actuellement à égalité au tir au bull."
}
func (textsFR) ErrNoInvitation() string { return "Cette invitation n’existe plus." }
func (textsFR) ErrCompleted() string {
	return "Le résultat est définitif, la partie ne peut plus être modifiée."
}
func (textsFR) Offline() string                  { return "Aucune connexion au serveur. Réessayez dans un instant." }
func (textsFR) ErrNotOver() string               { return "La partie n’est pas encore terminée." }
func (textsFR) NewVersion(version string) string { return "Version " + version + " disponible" }
func (textsFR) ErrGameOver() string              { return "La partie est déjà terminée." }
func (textsFR) ErrPullDartsFirst() string {
	return "Retirez d’abord les fléchettes pour laisser jouer le suivant."
}
func (textsFR) ErrNotReady() string      { return "Tous les invités n’ont pas encore accepté." }
func (textsFR) ErrAborted() string       { return "La partie a été abandonnée." }
func (textsFR) ErrNothingToUndo() string { return "Aucune fléchette à annuler." }
func (textsFR) ErrForbidden() string {
	return "Vous n’avez pas le droit de faire cela dans cette partie."
}

func (textsFR) HomeTitle() string { return "Accueil" }
func (textsFR) FriendRequests(n int) string {
	return "Vous avez " + strconv.Itoa(n) + " " + pluralFR(n, "nouvelle demande d’amitié.", "nouvelles demandes d’amitié.")
}
func (textsFR) Show() string                    { return "Afficher" }
func (textsFR) Tournaments() string             { return "Tournois" }
func (textsFR) TournamentInvitations() string   { return "Invitations à des tournois" }
func (textsFR) WithPlayers(names string) string { return "avec " + names }
func (textsFR) PlayerCount(n int) string {
	return strconv.Itoa(n) + " " + pluralFR(n, "joueur", "joueurs")
}
func (textsFR) GuestsHint() string {
	return "Pour les joueurs sans compte personnel. Vous seul les voyez."
}
func (textsFR) Name() string          { return "Nom" }
func (textsFR) GuestName() string     { return "Nom du joueur invité" }
func (textsFR) Add() string           { return "Ajouter" }
func (textsFR) RecentGames() string   { return "Parties récentes" }
func (textsFR) StatusAborted() string { return "abandonnée" }
func (textsFR) StatusWaiting() string { return "en attente" }
func (textsFR) StatusOver() string    { return "terminée" }
func (textsFR) StatusRunning() string { return "en cours" }
func (textsFR) SingleGame() string    { return "Partie simple" }
func (textsFR) Knockout() string      { return "Tournoi à élimination directe" }
func (textsFR) RoundRobin() string    { return "Tournoi toutes rondes" }
func (textsFR) TournamentHint(min, max int) string {
	return "Un tournoi nécessite " + strconv.Itoa(min) + " à " + strconv.Itoa(max) + " joueurs. L’ordre est tiré au sort ; chaque partie utilise les réglages choisis ici."
}
func (textsFR) Legs() string        { return "Manches" }
func (textsFR) LegsToWin() string   { return "Manches à gagner" }
func (textsFR) SetsToWin() string   { return "Sets à gagner" }
func (textsFR) MoreOptions() string { return "Plus d’options" }
func (textsFR) LegsHint() string {
	return "Le premier à finir gagne immédiatement la manche. Chaque manche est commencée par le joueur suivant. Avec des sets, ce nombre s’applique à chaque set."
}
func (textsFR) NoSets() string { return "Sans sets" }
func (textsFR) SetsHint() string {
	return "Le premier à gagner les manches d’un set remporte le set. Chaque set est commencé par le joueur suivant."
}
func (textsFR) WhoStarts() string { return "Qui commence" }
func (textsFR) BullOffOptionHint() string {
	return "– le plus proche du bull ; au millimètre avec les caméras"
}
func (textsFR) TurnLimit() string   { return "Temps par volée" }
func (textsFR) NoTurnLimit() string { return "Sans limite" }
func (textsFR) QuickMatch() string  { return "Partie rapide" }
func (textsFR) QuickMatchHint() string {
	return "Jouez contre un adversaire de votre niveau : rejoignez une partie en attente ou attendez un adversaire. Plus la recherche dure, plus l’écart de niveau autorisé augmente. X01 501 avec sortie sur double, tour de l’horloge avec bull final, entraînement par secteurs (simple intérieur, simple extérieur, double, triple, 20 réussites) ou Cricket standard : une manche, une minute par volée."
}
func (textsFR) FindOpponent() string { return "Trouver un adversaire" }
func (textsFR) QuickMatchWaiting() string {
	return "Recherche d’un adversaire de votre niveau. Plus l’attente dure, plus l’écart autorisé augmente. Gardez cette page ouverte, la partie commencera automatiquement."
}
func (textsFR) Strength() string    { return "Niveau" }
func (textsFR) AboutMine() string   { return "Proche du mien" }
func (textsFR) FilterBull() string  { return "Bull à la fin" }
func (textsFR) FilterSkips() string { return "Sauts sur doubles et triples" }
func (textsFR) TurnTime(seconds int) string {
	if seconds%60 == 0 {
		n := seconds / 60
		return strconv.Itoa(n) + " " + pluralFR(n, "minute", "minutes")
	}
	return strconv.Itoa(seconds) + " " + pluralFR(seconds, "seconde", "secondes")
}
func (textsFR) TurnLimitHint(skips int) string {
	return "Un joueur qui dépasse le temps perd sa volée. Après " + strconv.Itoa(skips) + " volées manquées de suite, il quitte la partie."
}
func (textsFR) RoundLimit() string { return "Tours par manche, au maximum" }
func (textsFR) RoundLimitHint() string {
	return "Après le dernier tour, le joueur en tête gagne la manche : le plus petit reste en X01, l’objectif le plus avancé au tour de l’horloge, le plus de réussites en entraînement par secteurs, le plus de points au Cricket (le moins en Cut-Throat), puis le plus de marques. En cas d’égalité, le dernier à avoir lancé dans le tour gagne. Le lancer libre s’arrête à cette limite."
}
func (textsFR) MaxRounds(n int) string {
	return "Au maximum " + strconv.Itoa(n) + " " + pluralFR(n, "tour", "tours")
}
func (textsFR) RoundOf(n, limit int) string {
	return "Tour " + strconv.Itoa(n) + "/" + strconv.Itoa(limit)
}
func (textsFR) TurnTimeLeft() string    { return "Temps restant pour la volée" }
func (textsFR) Players() string         { return "Joueurs" }
func (textsFR) InviteFriends() string   { return "Inviter des amis" }
func (textsFR) NoFriendsBefore() string { return "Ajoutez d’autres comptes dans " }
func (textsFR) NoFriendsAfter() string  { return " pour les inviter." }
func (textsFR) ManageFriends() string   { return "Gérer" }
func (textsFR) Board() string           { return "Cible" }
func (textsFR) NoBoard() string         { return "aucune" }
func (textsFR) X01Description() string {
	return "Partez de 301, 501 ou 701 et descendez exactement à 0."
}
func (textsFR) CricketDescription() string {
	return "Fermez les numéros de 15 à 20 (ou de 10 à 20) et le bull avec trois marques chacun, puis marquez des points sur ceux que vos adversaires n’ont pas fermés."
}
func (textsFR) FreeThrowDescription() string {
	return "Lancez où vous voulez : sans score ni vainqueur. Vos fléchettes alimentent votre carte des impacts."
}
func (textsFR) CricketVariant() string { return "Variante" }
func (textsFR) CricketVariantHint() string {
	return "Standard : marquez sur les numéros que vos adversaires n’ont pas fermés. Vous gagnez une fois tous vos numéros fermés si personne n’a plus de points. Cut-Throat : les points vont à vos adversaires et vous gagnez si personne n’en a moins."
}
func (textsFR) CricketNumbers() string { return "Numéros" }
func (textsFR) CricketNumbersHint() string {
	return "10–20 ajoute les numéros de 10 à 14. Cette variante est aussi appelée Tactics."
}
func (textsFR) StartScore() string           { return "Score de départ" }
func (textsFR) CheckOutWith() string         { return "Finir avec" }
func (textsFR) AnyDart() string              { return "n’importe quelle fléchette" }
func (textsFR) DoubleOrTriple() string       { return "double ou triple" }
func (textsFR) StartMode(mode string) string { return "Démarrer " + mode }
func (textsFR) Rules() string                { return "Règles" }
func (textsFR) ChooseMode() string           { return "Choisissez d’abord un mode de jeu." }

func (textsFR) BoardsHint() string {
	return "Vos cibles, par exemple à la maison et au club. En créant une partie, choisissez sa cible : les caméras y saisiront automatiquement les lancers."
}
func (textsFR) CameraTokenFor(board string) string { return "Jeton caméra pour « " + board + " »" }
func (textsFR) TokenShownOnce() string {
	return "Il n’est affiché qu’une seule fois. Saisissez ces deux valeurs dans « Réglages » de darts-o-cam, sur l’ordinateur des caméras :"
}
func (textsFR) Server() string      { return "Serveur" }
func (textsFR) CameraToken() string { return "Jeton caméra" }
func (textsFR) CalibrationHint() string {
	return "La calibration reste sur l’ordinateur des caméras, où darts-o-cam s’en charge, et non sur ce serveur."
}
func (textsFR) DownloadCam() string       { return "Télécharger darts-o-cam" }
func (textsFR) CameraTokenActive() string { return "Jeton caméra actif" }
func (textsFR) CreateCameraToken() string { return "Créer un jeton caméra" }
func (textsFR) NewCameraToken() string    { return "Créer un nouveau jeton caméra" }
func (textsFR) Delete() string            { return "Supprimer" }
func (textsFR) BoardNameExample() string  { return "Nom, par ex. sous-sol" }
func (textsFR) BoardName() string         { return "Nom de la cible" }
func (textsFR) Login() string             { return "Se connecter" }
func (textsFR) Register() string          { return "S’inscrire" }
func (textsFR) Username() string          { return "Identifiant" }
func (textsFR) Password() string          { return "Mot de passe" }
func (textsFR) NoAccountYet() string      { return "Pas encore de compte ?" }
func (textsFR) UsernameHint() string {
	return "De 3 à 32 caractères : lettres, chiffres, point, tiret ou tiret bas. Les autres joueurs l’utilisent pour vous inviter."
}
func (textsFR) Email() string         { return "E-mail" }
func (textsFR) EmailOptional() string { return "E-mail (facultatif)" }
func (textsFR) EmailHint() string {
	return "Facultatif. Aucun message n’y est encore envoyé ; l’adresse est seulement enregistrée pour votre compte. Videz le champ pour la supprimer."
}
func (textsFR) SaveEmail() string { return "Enregistrer" }
func (textsFR) IncognitoHint() string {
	return "Vos amis vous voient hors ligne, même quand vous êtes connecté ou en partie. Vous voyez toujours leur présence."
}
func (textsFR) AppearOffline() string { return "Apparaître hors ligne" }
func (textsFR) ErrInvalidEmail() string {
	return "Saisissez une adresse e-mail valide ou laissez le champ vide."
}
func (textsFR) ErrEmailTaken() string { return "Un autre compte utilise déjà cette adresse e-mail." }
func (textsFR) ErrTooManyLogins() string {
	return "Trop de tentatives échouées. Réessayez dans quelques minutes."
}
func (textsFR) ErrCaptcha() string {
	return "Veuillez confirmer que vous n’êtes pas un robot, puis réessayez."
}
func (textsFR) DisplayName() string { return "Nom affiché" }
func (textsFR) DisplayNameHint() string {
	return "Votre nom dans les parties. Laissez vide pour utiliser votre identifiant."
}
func (textsFR) PasswordHint() string  { return "Au moins 8 caractères." }
func (textsFR) CreateAccount() string { return "Créer un compte" }
func (textsFR) RegistrationClosed() string {
	return "Ce serveur n’accepte pas de nouvelles inscriptions pour le moment."
}
func (textsFR) AlreadyRegistered() string { return "Déjà inscrit ?" }

func (textsFR) FriendsHint() string {
	return "Vous ne pouvez inviter que vos amis aux parties. L’amitié est établie quand l’autre personne accepte votre demande."
}
func (textsFR) SendRequest() string       { return "Envoyer une demande" }
func (textsFR) RequestsToYou() string     { return "Demandes reçues" }
func (textsFR) AcceptRequest() string     { return "Accepter" }
func (textsFR) DeclineRequest() string    { return "Refuser" }
func (textsFR) YourFriends() string       { return "Vos amis" }
func (textsFR) NoFriendsYet() string      { return "Pas encore d’amis." }
func (textsFR) Remove() string            { return "Retirer" }
func (textsFR) SentRequests() string      { return "Demandes envoyées" }
func (textsFR) WithdrawRequest() string   { return "Retirer la demande" }
func (textsFR) PresenceOnline() string    { return "En ligne" }
func (textsFR) PresencePlaying() string   { return "En partie" }
func (textsFR) PresenceOffline() string   { return "Hors ligne" }
func (textsFR) TargetTraining() string    { return "Entraînement ciblé" }
func (textsFR) AllTargetGames() string    { return "Tous les jeux à objectifs" }
func (textsFR) TrainingSequences() string { return "Séquences" }
func (textsFR) TargetAccuracy() string    { return "Précision par type d’objectif" }
func (textsFR) TargetAccuracyHint() string {
	return "Réussites / tentatives. Chaque fléchette compte pour l’objectif visé, quel que soit son point d’impact."
}
func (textsFR) NoTargetAttempts() string {
	return "Aucune tentative dans des jeux à objectifs terminés pour le moment."
}
func (textsFR) StatsHint() string {
	return "Sur l’ensemble de vos parties et tournois terminés et ceux de vos invités."
}
func (textsFR) NoFinishedGames() string { return "Aucune partie terminée pour le moment." }
func (textsFR) Heatmap() string         { return "Où arrivent vos fléchettes" }
func (textsFR) AllModes() string        { return "Tous les modes" }
func (textsFR) RatePlayers() string     { return "Évaluez vos adversaires" }
func (textsFR) RatePlayersHint() string {
	return "À partir de 3 évaluations, les autres voient la proportion d’avis positifs, notamment dans la liste des parties ouvertes."
}
func (textsFR) ThumbUp() string         { return "Bon adversaire" }
func (textsFR) ThumbDown() string       { return "Mauvais adversaire" }
func (textsFR) RatingsReceived() string { return "Avis reçus des autres joueurs" }
func (textsFR) LeftEarly() string       { return "Départs anticipés (parties / tournois)" }
func (textsFR) BoardRequired() string   { return "Cible obligatoire" }
func (textsFR) BoardOnlyOption() string { return "Réserver aux joueurs avec une cible" }
func (textsFR) BoardOnlyHint() string {
	return "Chacun doit avoir une cible, vous et vos amis invités aussi. Les caméras transmettent les fléchettes sans saisie manuelle pour un jeu fluide."
}
func (textsFR) NeedsBoard() string { return "Il vous faut une cible pour rejoindre." }
func (textsFR) ErrBoardRequired() string {
	return "Cette partie est réservée aux joueurs avec une cible. Choisissez-en une."
}
func (textsFR) ErrBoardBusy() string {
	return "Cette cible est utilisée dans une partie en cours qui l’exige. Elle ne peut pas être réaffectée."
}
func (textsFR) ErrStarted() string { return "Le jeu a déjà commencé." }
func (textsFR) LobbyHint() string {
	return "Ajoutez vos joueurs et invitez des amis, puis démarrez. L’ordre de lancer est tiré au sort au démarrage."
}
func (textsFR) FirstPlayerHint() string {
	return "Le premier joueur du salon. Vous pourrez y ajouter d’autres joueurs et inviter des amis."
}
func (textsFR) StartsWhenFull() string {
	return "Ouvert aux inconnus : le jeu démarre dès que toutes les places sont prises."
}
func (textsFR) StartTournament() string { return "Démarrer le tournoi" }
func (textsFR) NewGuest() string        { return "Nouvel invité" }
func (textsFR) Bot() string             { return "Adversaire virtuel" }
func (textsFR) AgainstPeople() string   { return "Contre des personnes" }
func (textsFR) AgainstBots() string     { return "Contre des adversaires virtuels" }
func (textsFR) Opponents() string       { return "Adversaires" }
func (textsFR) BotStrength() string     { return "Niveau" }
func (textsFR) BotMark(spread, strength string) string {
	return "(virtuel, " + spread + ", " + strength + ")"
}
func (textsFR) BotAverage(average float64) string {
	return "≈ " + strconv.Itoa(int(math.Round(average))) + " de moyenne"
}
func (t textsFR) BotHitRate(rate float64) string { return "≈ " + t.Percent(rate) + " de réussite" }
func (t textsFR) BotMPR(mpr float64) string      { return "≈ " + t.Decimal(mpr) + " MPR" }
func (textsFR) ErrNoBots() string {
	return "Les adversaires virtuels ne jouent que dans les parties avec vainqueur que vous organisez, ni dans les parties ouvertes aux inconnus ni dans les tournois."
}
func (textsFR) ErrNoWinner() string {
	return "Le lancer libre n’a pas de vainqueur : il ne se joue ni en manches ou sets, ni avec tir au bull, ni ouvert aux inconnus, ni en tournoi."
}
func (textsFR) ErrBotBoard() string { return "Un adversaire virtuel n’utilise pas de cible." }
func (textsFR) BotThrows() string   { return "L’adversaire virtuel lance" }
func (textsFR) ErrTooManyBots(max int) string {
	return "Vous pouvez avoir au maximum " + strconv.Itoa(max) + " adversaires virtuels. Ils sont tous déjà en partie."
}
func (t textsFR) ErrBotSpread(min, max float64) string {
	return "La dispersion d’un adversaire virtuel doit être comprise entre " + t.Decimal(min) + " et " + t.Decimal(max) + " mm."
}
func (textsFR) Invite() string          { return "Inviter" }
func (textsFR) RemoveFromLobby() string { return "Retirer" }
func (textsFR) Save() string            { return "Enregistrer" }
func (textsFR) Guests() string          { return "Invités" }
func (textsFR) NoGuests() string {
	return "Pas encore d’invités. Ajoutez-les dans le salon d’une partie."
}
func (textsFR) ErrPlayerBusy(name string) string {
	return name + " participe déjà à une autre partie ou à un tournoi."
}
func (textsFR) HeatmapDarts(n int) string {
	return strconv.Itoa(n) + " " + pluralFR(n, "fléchette détectée", "fléchettes détectées") + " par caméra"
}
func (textsFR) HeatmapNone() string {
	return "Les fléchettes détectées par caméra apparaîtront ici."
}
func (textsFR) Count180() string       { return "Volées à 180" }
func (textsFR) GamesWinsLegs() string  { return "Parties / victoires / manches" }
func (textsFR) SetsWonLabel() string   { return "Sets gagnés" }
func (textsFR) TournamentsWon() string { return "Tournois / gagnés" }
func (textsFR) HighestFinish() string  { return "Meilleure finition" }
func (textsFR) BestLeg() string        { return "Meilleure manche" }
func (textsFR) AvgLegTime() string     { return "Durée moyenne d’une manche" }
func (textsFR) AvgGameTime() string    { return "Durée moyenne d’une partie" }
func (textsFR) NDarts(n int) string {
	return strconv.Itoa(n) + " " + pluralFR(n, "fléchette", "fléchettes")
}
func (textsFR) Games() string                     { return "Parties" }
func (textsFR) DartsHits() string                 { return "Fléchettes / réussites" }
func (textsFR) DartsMarks() string                { return "Fléchettes / marques" }
func (textsFR) Marks() string                     { return "Marques" }
func (textsFR) NMarks(n int) string               { return strconv.Itoa(n) + " " + pluralFR(n, "marque", "marques") }
func (textsFR) PointsGiven() string               { return "Points donnés" }
func (textsFR) InvitedToTournament() string       { return "Vous êtes invité à ce tournoi." }
func (textsFR) WinsTournament(name string) string { return "🏆 " + name + " remporte le tournoi !" }
func (textsFR) LeaveTournament() string           { return "Quitter le tournoi" }
func (textsFR) LeaveTournamentConfirm() string {
	return "Vraiment quitter le tournoi ? Les autres continuent sans vous et vos matchs non joués sont remportés par vos adversaires."
}
func (textsFR) YouLeftTournament() string {
	return "Vous avez quitté ce tournoi. Vous pouvez encore le consulter."
}
func (textsFR) Walkover() string      { return "victoire par forfait" }
func (textsFR) LeaveAndRetry() string { return "Quitter et créer la nouvelle partie" }
func (textsFR) Bracket() string       { return "Tableau du tournoi" }
func (t textsFR) RoundName(rounds, round int) string {
	switch rounds - round {
	case 0:
		return "Finale"
	case 1:
		return "Demi-finales"
	case 2:
		return "Quarts de finale"
	case 3:
		return "Huitièmes de finale"
	case 4:
		return "Seizièmes de finale"
	}
	return t.RoundN(round)
}
func (textsFR) Bye() string           { return "exempt" }
func (textsFR) Open() string          { return "à jouer" }
func (textsFR) StartGame() string     { return "Démarrer la partie" }
func (textsFR) RunningToGame() string { return "en cours – voir la partie" }
func (textsFR) ToGame() string        { return "voir la partie" }
func (textsFR) Table() string         { return "Classement" }
func (textsFR) Wins() string          { return "Victoires" }
func (textsFR) TieBreakHint(unit string) string {
	return "À égalité de victoires, le départage se fait sur les " + unit + " : différence entre gains et pertes, puis nombre de gains, puis tirage au sort."
}
func (textsFR) Finish() string              { return "Finition" }
func (textsFR) TournamentStatsHint() string { return "Sur les parties terminées de ce tournoi." }
func (textsFR) ErrLogin() string            { return "Identifiant ou mot de passe incorrect." }
func (textsFR) ErrUsernameTaken() string    { return "Cet identifiant est déjà pris." }
func (textsFR) ErrRegisterInput() string {
	return "Vérifiez l’identifiant (3 à 32 caractères : lettres, chiffres, . - _) et le mot de passe (au moins 8 caractères)."
}
func (textsFR) ErrEnterName() string      { return "Veuillez saisir un nom." }
func (textsFR) ErrGuestNameTaken() string { return "Vous avez déjà un joueur portant ce nom." }
func (textsFR) ErrGameNotStarted() string {
	return "La partie n’a pas pu démarrer. Vérifiez les réglages."
}
func (textsFR) ErrTournamentPlayers(min, max int) string {
	return "Un tournoi nécessite " + strconv.Itoa(min) + " à " + strconv.Itoa(max) + " joueurs : vous, des invités et des amis."
}
func (textsFR) ErrUnknownUser(username string) string {
	return "Aucun compte ne porte l’identifiant « " + username + " »."
}
func (textsFR) ErrNotFriend(username string) string {
	return "« " + username + " » ne fait pas partie de vos amis. Vous ne pouvez pas l’inviter."
}
func (textsFR) ErrInviteSelf() string {
	return "Vous ne pouvez pas vous inviter vous-même. Cochez plutôt votre nom parmi les joueurs."
}
func (textsFR) ErrAlreadyFriends() string {
	return "Vous êtes déjà amis ou une demande est en attente."
}
func (textsFR) ErrFriendSelf() string { return "Vous ne pouvez pas vous ajouter comme ami." }
func (textsFR) ErrMatchNotStartable() string {
	return "Cette partie ne peut pas démarrer pour le moment."
}
func (textsFR) SegmentTraining() string { return "Entraînement par secteurs" }
func (textsFR) ShanghaiRules() string {
	return "À chaque tour, tous les joueurs visent le même numéro, dans l’ordre croissant. Seul ce numéro rapporte des points. Un simple, un double et un triple dans une même volée, dans n’importe quel ordre, font gagner immédiatement la manche. Sinon, le meilleur score gagne après le dernier tour."
}
func (textsFR) ShanghaiRequirements() string {
	return "Le Shanghai utilise un numéro commun à chaque tour, dans l’ordre croissant."
}
func (textsFR) TrainingPresets() string     { return "Entraînements prédéfinis" }
func (textsFR) TrainingDoublesOnly() string { return "Doubles uniquement" }
func (textsFR) TrainingTriplesOnly() string { return "Triples uniquement" }
func (textsFR) SegmentTrainingDescription() string {
	return "Par défaut, tous les joueurs ont le même objectif aléatoire à chaque tour. Simple accepte les deux zones simples. Tout secteur accepte les simples, doubles et triples du numéro choisi. Personnalisez les objectifs et la condition de victoire ci-dessous."
}
func (textsFR) AnyField() string         { return "Tout secteur" }
func (textsFR) Inner() string            { return "Intérieur" }
func (textsFR) Outer() string            { return "Extérieur" }
func (textsFR) TargetFields() string     { return "Secteurs visés · choisissez-en au moins un" }
func (textsFR) HitsToWin() string        { return "Réussites pour gagner une manche" }
func (textsFR) CustomTraining() string   { return "Personnaliser l’entraînement" }
func (textsFR) TrainingRange() string    { return "Numéros de / à" }
func (textsFR) TrainingStart() string    { return "Plus petit numéro" }
func (textsFR) TrainingEnd() string      { return "Plus grand numéro" }
func (textsFR) TrainingOrder() string    { return "Ordre des objectifs" }
func (textsFR) TrainingRandom() string   { return "Aléatoire" }
func (textsFR) TrainingUp() string       { return "Croissant" }
func (textsFR) TrainingDown() string     { return "Décroissant" }
func (textsFR) TrainingPersonal() string { return "Objectifs propres à chaque joueur" }
func (textsFR) TrainingShared() string   { return "Objectif commun" }
func (textsFR) TrainingChange() string {
	return "Étapes avant de changer d’objectif (0 = à chaque tour)"
}
func (textsFR) TrainingAll() string            { return "Gagner en touchant chaque objectif au moins une fois" }
func (textsFR) TrainingWinCondition() string   { return "Comment gagner une manche" }
func (textsFR) TrainingFinishSequence() string { return "Atteindre la fin de la séquence" }
func (textsFR) TrainingSequenceRequirements() string {
	return "Atteindre la fin de la séquence exige l’ordre croissant, des objectifs propres à chaque joueur et une étape par changement d’objectif."
}
func (textsFR) TrainingBullFinish() string {
	return "Le bull est le dernier objectif et ne peut pas être sauté."
}
func (textsFR) TrainingProgress() string { return "Progression" }
func (textsFR) TrainingSkips() string {
	return "Avec les sauts activés, un double ou un triple sur l’objectif fait avancer de 2 ou 3 étapes et compte pour une réussite."
}
func (textsFR) TrainingSkipsUnavailable() string {
	return "Les sauts s’appliquent uniquement avec un nombre de réussites à atteindre et au moins une étape par changement, ou en jouant jusqu’à la fin de la séquence."
}
func (textsFR) TrainingAfterSteps(n int) string {
	return fmt.Sprintf("Après %d %s", n, pluralFR(n, "étape", "étapes"))
}
func (textsFR) TrainingHint() string {
	return "Pour un secteur fixe, choisissez un seul type de secteur et saisissez deux fois le même numéro. Pour le bull seul, cochez uniquement Bull. Quand l’objectif change après des réussites, chaque réussite fait avancer d’une étape par défaut. Avec un objectif commun, les étapes de tous les joueurs contribuent au changement. Seules vos propres réussites comptent pour votre victoire."
}
func (textsFR) TrainingEachRound() string { return "À chaque tour" }
func (textsFR) TrainingCleared() string   { return "Objectifs touchés" }
func (textsFR) TrainingSwitch() string    { return "Changement d’objectif" }
func (textsFR) ErrTrainingRange() string {
	return "Choisissez des numéros de 1 à 20, le plus petit en premier. Pour un seul numéro, saisissez-le deux fois."
}
func (textsFR) ErrTrainingTarget() string { return "Choisissez au moins un secteur ou le bull." }
func (textsFR) TrainingGoalCount(n int) string {
	return strconv.Itoa(n) + " " + pluralFR(n, "objectif à toucher", "objectifs à toucher")
}
func (textsFR) TrainingGoalScoring() string {
	return "À la limite de tours, le joueur ayant touché le plus d’objectifs distincts gagne. Toucher à nouveau un objectif compte pour la précision et pour les changements d’objectif fondés sur les réussites. Chaque objectif ne rapporte qu’un point au score."
}
func (textsFR) TrainingGoalLimit(n int) string {
	return fmt.Sprintf("Avec un objectif par tour, la manche sera départagée à la limite de %d tours. Choisissez moins d’objectifs ou un changement après des réussites pour pouvoir tous les toucher.", n)
}
