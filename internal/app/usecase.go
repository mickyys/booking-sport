package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"regexp"
	"strings"
	"time"

	"github.com/hamp/booking-sport/internal/domain"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/sync/errgroup"
)

type SportCenterRepository interface {
	Create(ctx context.Context, center *domain.SportCenter) error
	Update(ctx context.Context, center *domain.SportCenter) error
	UpdateSettings(ctx context.Context, id primitive.ObjectID, slug *string, cancellationHours *int, retentionPercent *int, partialPaymentEnabled *bool, partialPaymentPercent *int, imageURL *string, marketplaceFeePercent *int, branding *domain.SportCenterBranding, address *string, city *string, coordinates *domain.Coordinates, paymentMode *string) error
	FindByID(ctx context.Context, id primitive.ObjectID) (*domain.SportCenter, error)
	FindBySlug(ctx context.Context, slug string) (*domain.SportCenter, error)
	FindBySubdomain(ctx context.Context, subdomain string) (*domain.SportCenter, error)
	FindByNameAndRUT(ctx context.Context, name, rut string) (*domain.SportCenter, error)
	FindByAdminEmail(ctx context.Context, email string) (*domain.SportCenter, error)
	FindByHost(ctx context.Context, host string) (*domain.SportCenter, error)
	FindAll(ctx context.Context) ([]domain.SportCenter, error)
	FindPaged(ctx context.Context, page, limit int, name, city string, date *time.Time, hour *int, lat, lng, radiusKm *float64, priorityCity string) ([]domain.SportCenter, int64, bool, error)
	FindByUserID(ctx context.Context, userID string) ([]domain.SportCenter, error)
	GetCities(ctx context.Context) ([]string, error)
	UpdateMercadoPagoConfig(ctx context.Context, id primitive.ObjectID, config *domain.MercadoPagoConfig) error
}

type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	FindByUsername(ctx context.Context, username string) (*domain.User, error)
}

type BookingRepository interface {
	Create(ctx context.Context, booking *domain.Booking) error
	Update(ctx context.Context, booking *domain.Booking) error
	FindByID(ctx context.Context, id primitive.ObjectID) (*domain.Booking, error)
	FindByPreferenceID(ctx context.Context, preferenceID string) (*domain.Booking, error)
	FindByMPPreferenceID(ctx context.Context, preferenceID string) (*domain.Booking, error)
	FindByMPPaymentID(ctx context.Context, paymentID string) (*domain.Booking, error)
	FindByBookingCode(ctx context.Context, code string) (*domain.Booking, error)
	UpdateStatus(ctx context.Context, id primitive.ObjectID, status domain.BookingStatus) error
	ConfirmPayment(ctx context.Context, id primitive.ObjectID, status domain.BookingStatus, paidAmount, pendingAmount float64, paymentInfo *domain.PaymentInfo) error
	MarkBalanceAsPaid(ctx context.Context, id primitive.ObjectID, modifiedBy string) error
	UndoBalancePayment(ctx context.Context, id primitive.ObjectID, modifiedBy string) error
	UpdateCancellation(ctx context.Context, id primitive.ObjectID, status domain.BookingStatus, cancelledBy string, reason string) error
	UpdateMPPaymentID(ctx context.Context, id primitive.ObjectID, mpPaymentID string) error
	AddRefundByBookingID(ctx context.Context, bookingID primitive.ObjectID, refund domain.Refund) error
	FindByCourtAndDate(ctx context.Context, courtID primitive.ObjectID, date time.Time) ([]domain.Booking, error)
	FindBySportCenterAndDate(ctx context.Context, centerID primitive.ObjectID, date time.Time) ([]domain.Booking, error)
	FindByRecurringIDAndDate(ctx context.Context, recurringID string, date time.Time) (*domain.Booking, error)
	CreateRecurringBooking(ctx context.Context, booking *domain.Booking) error
	CancelFutureByRecurringID(ctx context.Context, recurringID string, from time.Time, cancelledBy, reason string) (int64, error)
	DeleteByRecurringID(ctx context.Context, recurringID string) (int64, error)
	ClearRecurringID(ctx context.Context, id primitive.ObjectID) error
	FindConfirmedBySlot(ctx context.Context, courtID primitive.ObjectID, date time.Time, hour int, minutes int) (*domain.Booking, error)
	// FindOccupancy devuelve las reservas activas (confirmed/pending) que se
	// solapan con el intervalo [startUTC, endUTC). excludeBookingID permite
	// ignorar la propia reserva al reprogramar.
	FindOccupancy(ctx context.Context, courtID primitive.ObjectID, startUTC, endUTC time.Time, excludeBookingID *primitive.ObjectID) ([]domain.Booking, error)
	FindConfirmedByCourtAndDate(ctx context.Context, courtID primitive.ObjectID, date time.Time) ([]domain.Booking, error)
	HasConfirmedBookingsAfter(ctx context.Context, courtID primitive.ObjectID, hour int, since time.Time) (bool, error)
	FindConfirmedBookingsAfter(ctx context.Context, courtID primitive.ObjectID, hour int, since time.Time) ([]domain.Booking, error)
	FindPendingBySlot(ctx context.Context, courtID primitive.ObjectID, date time.Time, hour int, minutes int) (*domain.Booking, error)
	FindByUserID(ctx context.Context, userID string) ([]domain.Booking, error)
	FindByUserIDPaged(ctx context.Context, userID string, page, limit int, isOld bool) ([]domain.BookingSummary, int64, error)
	CountConfirmedByUserID(ctx context.Context, userID string) (int64, error)
	FindByUserIDAndStatusPaged(ctx context.Context, userID string, cancelled domain.BookingStatus, page int, limit int) ([]domain.BookingSummary, int64, error)
	Delete(ctx context.Context, id primitive.ObjectID) error
	FindActiveSeriesByCourtHour(ctx context.Context, courtID primitive.ObjectID, hour int) ([]domain.Booking, error)
	FindActiveSeriesByCourtHourAfter(ctx context.Context, courtID primitive.ObjectID, hour int, since time.Time) ([]domain.Booking, error)
	DeleteBySeriesID(ctx context.Context, seriesID string) error
	FinishSeries(ctx context.Context, seriesID string, centerIDs []primitive.ObjectID, finishedBy, reason string, now time.Time) (int64, error)
	GetDashboardData(ctx context.Context, sportCenterIDs []primitive.ObjectID, page, limit int, dateStr, name string, code string, status string) (*domain.AdminDashboardData, error)
	GetRecurringSeries(ctx context.Context, centerIDs []primitive.ObjectID, sportCenterID string) ([]domain.RecurringSeries, error)
	UpdateLockExpiresAt(ctx context.Context, id primitive.ObjectID, expiresAt time.Time) error
	UpdateHoldID(ctx context.Context, id primitive.ObjectID, holdID primitive.ObjectID) error
	MarkExpired(ctx context.Context, id primitive.ObjectID) error
	ConfirmPaymentWithVersion(ctx context.Context, id primitive.ObjectID, status domain.BookingStatus, paidAmount, pendingAmount float64, currentVersion int, paymentInfo *domain.PaymentInfo) error
	GetDB() *mongo.Database
	Collection() *mongo.Collection
}

// PaymentReconcileStore son las operaciones atómicas que necesita la
// reconciliación de pagos de Mercado Pago. Se descubre por type assertion sobre
// BookingRepository para no obligar a todos los dobles de prueba a implementarla.
type PaymentReconcileStore interface {
	// ClaimPaymentTransition cambia el estado solo si la reserva sigue en
	// `expected`. Devuelve true únicamente al llamador que ganó la transición.
	ClaimPaymentTransition(ctx context.Context, id primitive.ObjectID, expected, next domain.BookingStatus, paidAmount, pendingAmount float64, paymentInfo *domain.PaymentInfo, mpPaymentID, mpStatus string) (bool, error)
	MarkPaymentSync(ctx context.Context, id primitive.ObjectID, mpStatus, mpPaymentID string, at time.Time) error
	// ClaimConfirmationEmail devuelve true si este llamador debe enviar el correo.
	ClaimConfirmationEmail(ctx context.Context, id primitive.ObjectID, at time.Time) (bool, error)
	ReleaseConfirmationEmail(ctx context.Context, id primitive.ObjectID) error
	FindPendingMercadoPago(ctx context.Context, createdAfter, createdBefore time.Time, limit int) ([]domain.Booking, error)
}

type RecurringReservationRepository interface {
	Create(ctx context.Context, reservation *domain.RecurringReservation) error
	FindByID(ctx context.Context, id primitive.ObjectID) (*domain.RecurringReservation, error)
	FindByCourtAndHour(ctx context.Context, courtID primitive.ObjectID, hour int, minutes int) (*domain.RecurringReservation, error)
	FindByCourtHourAndDay(ctx context.Context, courtID primitive.ObjectID, hour int, minutes int, dayOfWeek int) (*domain.RecurringReservation, error)
	FindActiveByCourtAndHour(ctx context.Context, courtID primitive.ObjectID, hour int, minutes int) (*domain.RecurringReservation, error)
	FindAllActive(ctx context.Context) ([]domain.RecurringReservation, error)
	FindByCenterID(ctx context.Context, centerID primitive.ObjectID) ([]domain.RecurringReservation, error)
	FindAdminByCenterID(ctx context.Context, centerID primitive.ObjectID) ([]domain.RecurringReservation, error)
	FindByCenterIDAndDayOfWeek(ctx context.Context, centerID primitive.ObjectID, dayOfWeek int) ([]domain.RecurringReservation, error)
	FindByCourtID(ctx context.Context, courtID primitive.ObjectID) ([]domain.RecurringReservation, error)
	Update(ctx context.Context, reservation *domain.RecurringReservation) error
	Cancel(ctx context.Context, id primitive.ObjectID, cancelledBy string, reason string) error
	Finish(ctx context.Context, id primitive.ObjectID, finishedBy string, reason string, finishedAt time.Time) error
	Delete(ctx context.Context, id primitive.ObjectID) error
	AddCancelledDate(ctx context.Context, id primitive.ObjectID, date string) error
	UpdateGenerationState(ctx context.Context, id primitive.ObjectID, at time.Time, ok bool, errMsg string, created int, issues []domain.RecurringGenerationIssue) error
}

// JobLockRepository implementa un lock distribuido simple en MongoDB para
// evitar ejecuciones concurrentes de jobs idempotentes.
type JobLockRepository interface {
	TryAcquire(ctx context.Context, name, owner string, ttl time.Duration, now time.Time) (bool, error)
	Release(ctx context.Context, name, owner string) error
}

// CenterWelcomeEmail son los datos del correo de bienvenida que se envía al
// administrador tras registrar su centro deportivo en el onboarding.
type CenterWelcomeEmail struct {
	To         string // correo del administrador
	UserName   string // nombre del usuario en Auth0; vacío → saluda con el correo
	CenterName string
	Address    string
	TenantURL  string // URL pública del centro (https://{slug}.{PLATFORM_DOMAIN})
	LoginURL   string // URL de inicio de sesión del panel admin
	SetupURL   string // ticket de Auth0 para configurar la clave (solo cuentas nuevas); vacío = cuenta existente
}

// CenterInvitationEmail son los datos del correo que recibe una persona
// invitada como administradora de un centro deportivo ya existente.
type CenterInvitationEmail struct {
	To         string
	UserName   string // nombre indicado al invitar; vacío → saluda con el correo
	CenterName string
	Address    string
	TenantURL  string
	LoginURL   string
	SetupURL   string // ticket de Auth0 para crear la clave (solo cuentas nuevas)
}

// Mailer envía correos transaccionales (p. ej. confirmación de reserva)
type Mailer interface {
	SendBookingConfirmation(ctx context.Context, booking *domain.Booking, cancellationHours, retentionPercent int, paidAmount, pendingAmount float64) error
	SendBookingCancellation(ctx context.Context, booking *domain.Booking) error
	SendContactEmail(ctx context.Context, to string, name string, email string, phone string, sportCenterName string, message string) error
	SendCenterOnboardWelcome(ctx context.Context, data CenterWelcomeEmail) error
	SendCenterInvitation(ctx context.Context, data CenterInvitationEmail) error
}

// MembershipRepository persiste planes de socios, socios y los artefactos de
// verificación (código por correo y token temporal).
type MembershipRepository interface {
	CreatePlan(ctx context.Context, plan *domain.MembershipPlan) error
	UpdatePlan(ctx context.Context, plan *domain.MembershipPlan) error
	FindPlanByID(ctx context.Context, id primitive.ObjectID) (*domain.MembershipPlan, error)
	FindPlansByCenter(ctx context.Context, centerID primitive.ObjectID) ([]domain.MembershipPlan, error)
	DeletePlan(ctx context.Context, id primitive.ObjectID) error

	CreateMember(ctx context.Context, member *domain.Member) error
	UpdateMember(ctx context.Context, member *domain.Member) error
	FindMemberByID(ctx context.Context, id primitive.ObjectID) (*domain.Member, error)
	FindMemberByDocument(ctx context.Context, centerID primitive.ObjectID, document string) (*domain.Member, error)
	FindMembersByCenter(ctx context.Context, centerID primitive.ObjectID) ([]domain.Member, error)
	DeleteMember(ctx context.Context, id primitive.ObjectID) error

	CreateVerification(ctx context.Context, verification *domain.MemberVerification) error
	FindVerificationByID(ctx context.Context, id primitive.ObjectID) (*domain.MemberVerification, error)
	IncrementVerificationAttempts(ctx context.Context, id primitive.ObjectID) error
	ConsumeVerification(ctx context.Context, id primitive.ObjectID, at time.Time) error

	CreateMemberToken(ctx context.Context, token *domain.MemberToken) error
	FindMemberTokenByHash(ctx context.Context, hash string) (*domain.MemberToken, error)
}

// DiscountRepository persiste códigos de descuento, contadores atómicos por
// usuario y el historial de usos.
type DiscountRepository interface {
	CreateCode(ctx context.Context, code *domain.DiscountCode) error
	CreateCodes(ctx context.Context, codes []domain.DiscountCode) error
	FindCodeByID(ctx context.Context, id primitive.ObjectID) (*domain.DiscountCode, error)
	FindCodeByCode(ctx context.Context, centerID primitive.ObjectID, code string) (*domain.DiscountCode, error)
	FindCodesByCenter(ctx context.Context, centerID primitive.ObjectID) ([]domain.DiscountCode, error)
	FindCodesByBatch(ctx context.Context, centerID primitive.ObjectID, batchID string) ([]domain.DiscountCode, error)
	UpdateCodeStatus(ctx context.Context, id primitive.ObjectID, status domain.DiscountCodeStatus) error
	UpdateBatchStatus(ctx context.Context, centerID primitive.ObjectID, batchID string, status domain.DiscountCodeStatus) error
	TryIncrementCodeUsed(ctx context.Context, id primitive.ObjectID, maxUses int) (bool, error)
	ReleaseCodeUsed(ctx context.Context, id primitive.ObjectID) error

	TryReserveCounter(ctx context.Context, centerID primitive.ObjectID, source string, sourceID primitive.ObjectID, identityKey, periodKey string, limit int) (bool, error)
	FindCounter(ctx context.Context, source string, sourceID primitive.ObjectID, identityKey, periodKey string) (*domain.DiscountUsageCounter, error)
	ConfirmCounter(ctx context.Context, source string, sourceID primitive.ObjectID, identityKey, periodKey string) error
	ReleaseCounter(ctx context.Context, source string, sourceID primitive.ObjectID, identityKey, periodKey string) error
	ReleaseConfirmedCounter(ctx context.Context, source string, sourceID primitive.ObjectID, identityKey, periodKey string) error

	CreateUsage(ctx context.Context, usage *domain.DiscountUsage) error
	FindUsageByBookingID(ctx context.Context, bookingID primitive.ObjectID) (*domain.DiscountUsage, error)
	FindUsagesByCodeID(ctx context.Context, codeID primitive.ObjectID) ([]domain.DiscountUsage, error)
	FindUsagesByCenter(ctx context.Context, centerID primitive.ObjectID, limit int) ([]domain.DiscountUsage, error)
	UpdateUsageStatus(ctx context.Context, bookingID primitive.ObjectID, status string) error
}

type UserDeviceRepository interface {
	Upsert(ctx context.Context, device *domain.UserDevice) error
	FindByUserIDAndApp(ctx context.Context, userID, app string) ([]domain.UserDevice, error)
	FindBySportCenterIDAndApp(ctx context.Context, centerID, app string) ([]domain.UserDevice, error)
	FindByGuestDeviceID(ctx context.Context, guestDeviceID string) ([]domain.UserDevice, error)
	DeleteByTokenAndApp(ctx context.Context, token, app, userID string) error
	DeleteByTokens(ctx context.Context, tokens []string) error
}

// NotificationDeliveryRepository evita enviar dos veces el mismo aviso.
type NotificationDeliveryRepository interface {
	Claim(ctx context.Context, dedupeKey, channel string) (bool, error)
}

type NotificationService interface {
	SendPushNotification(ctx context.Context, msg NotificationMessage) (PushResult, error)
}

// NotificationMessage es un envío FCM ya resuelto: tokens, texto, payload y
// audiencia (define canal, sonido e ícono en el dispositivo).
type NotificationMessage struct {
	Tokens   []string
	Title    string
	Body     string
	Data     map[string]string
	Type     string
	Audience string // domain.DeviceAppAdmin | domain.DeviceAppClient
}

// PushResult resume el multicast y lista los tokens que FCM declaró inválidos
// para poder podarlos.
type PushResult struct {
	SuccessCount  int
	FailureCount  int
	InvalidTokens []string
}

type SlotHoldRepository interface {
	Insert(ctx context.Context, hold *domain.SlotHold) error
	FindBySlot(ctx context.Context, courtID primitive.ObjectID, date time.Time, hour int, minutes int) (*domain.SlotHold, error)
	FindByBookingID(ctx context.Context, bookingID primitive.ObjectID) (*domain.SlotHold, error)
	FindActiveByCourtAndDate(ctx context.Context, courtID primitive.ObjectID, date time.Time) ([]domain.SlotHold, error)
	RenewExpiration(ctx context.Context, holdID primitive.ObjectID, newExpiresAt time.Time) error
	SetBookingID(ctx context.Context, holdID primitive.ObjectID, bookingID primitive.ObjectID) error
	DeleteIfExpired(ctx context.Context, holdID primitive.ObjectID, expectedExpiresAt time.Time) (bool, error)
	Delete(ctx context.Context, holdID primitive.ObjectID) error
	TryClaimSlot(ctx context.Context, hold *domain.SlotHold) (*domain.SlotHold, error)
	FindOneAndDeleteIfExpired(ctx context.Context, courtID primitive.ObjectID, date time.Time, hour int, minutes int) (*domain.SlotHold, error)
}

// MPDisconnector permite revocar y borrar las credenciales de Mercado Pago de
// un centro cuando se desactiva el cobro online.
type MPDisconnector interface {
	DisconnectByCenterID(ctx context.Context, centerID primitive.ObjectID) error
}

type SportCenterUseCase struct {
	repo                     SportCenterRepository
	courtRepo                CourtRepository
	userRepo                 UserRepository
	bookingRepo              BookingRepository
	holdRepo                 SlotHoldRepository
	recurringReservationRepo RecurringReservationRepository
	spaceRepo                SpaceRepository
	ruleRepo                 ScheduleRuleRepository
	scheduleResolver         *ScheduleResolver
	mpDisconnector           MPDisconnector
	exceptionPartialSyncer   partialPaymentSlotSyncer
}

// partialPaymentSlotSyncer es opcional para no ampliar los repositorios de
// horarios: propaga el pago parcial del centro a todas sus franjas.
type partialPaymentSlotSyncer interface {
	SyncPartialPaymentSlots(ctx context.Context, centerID primitive.ObjectID, partialPaymentEnabled bool) (int64, error)
}

// SetExceptionPartialSyncer inyecta el repositorio de excepciones de horario
// para alinear también sus franjas con el pago parcial del centro.
func (uc *SportCenterUseCase) SetExceptionPartialSyncer(s partialPaymentSlotSyncer) {
	uc.exceptionPartialSyncer = s
}

// syncPartialPaymentSlots aplica el pago parcial del centro a todas las
// franjas (reglas semanales, excepciones y horario legacy), incluidas las que
// tenían un valor propio. Los errores se registran sin interrumpir el guardado.
func (uc *SportCenterUseCase) syncPartialPaymentSlots(ctx context.Context, centerID primitive.ObjectID, enabled bool) {
	type target struct {
		name   string
		syncer partialPaymentSlotSyncer
	}
	var targets []target
	if s, ok := uc.ruleRepo.(partialPaymentSlotSyncer); ok {
		targets = append(targets, target{"schedule_rules", s})
	}
	if uc.exceptionPartialSyncer != nil {
		targets = append(targets, target{"schedule_exceptions", uc.exceptionPartialSyncer})
	}
	if uc.courtRepo != nil {
		targets = append(targets, target{"courts", uc.courtRepo})
	}
	if uc.spaceRepo != nil {
		targets = append(targets, target{"spaces", uc.spaceRepo})
	}

	for _, s := range targets {
		n, err := s.syncer.SyncPartialPaymentSlots(ctx, centerID, enabled)
		if err != nil {
			log.Printf("[SYNC] Error syncing partial payment in %s: %v", s.name, err)
			continue
		}
		log.Printf("[SYNC] Synced %d %s docs with partial payment = %v", n, s.name, enabled)
	}
}

// SetMPDisconnector inyecta el caso de uso de Mercado Pago Connect para poder
// revocar credenciales al cambiar la modalidad comercial a "solo reservas".
func (uc *SportCenterUseCase) SetMPDisconnector(disconnector MPDisconnector) {
	uc.mpDisconnector = disconnector
}

type EnrichedCourtSchedule struct {
	Hour            int                 `json:"hour"`
	Minutes         int                 `json:"minutes"`
	Price           float64             `json:"price"`
	Status          string              `json:"status"`
	PaymentRequired bool                `json:"payment_required"`
	PaymentOptional bool                `json:"payment_optional"`
	BookingID       *primitive.ObjectID `json:"booking_id,omitempty"`
	// SeriesID agrupa las reservas generadas por una reserva recurrente de N semanas.
	SeriesID string `json:"series_id,omitempty"`
	// Información del cliente cuando la franja está reservada (opcional)
	CustomerName  string `json:"customer_name,omitempty"`
	CustomerEmail string `json:"customer_email,omitempty"`
	CustomerPhone string `json:"customer_phone,omitempty"`
	BookingCode   string `json:"booking_code,omitempty"`
	PaymentMethod string `json:"payment_method,omitempty"`
	// Información de pago parcial
	PaidAmount            float64 `json:"paid_amount,omitempty"`
	PendingAmount         float64 `json:"pending_amount,omitempty"`
	ServiceFeeAmount      float64 `json:"service_fee_amount,omitempty"`
	IsPartialPayment      bool    `json:"is_partial_payment"`
	PartialPaymentPaid    bool    `json:"partial_payment_paid"`
	PartialPaymentEnabled *bool   `json:"partial_payment_enabled,omitempty"`
	// Información de reserva recurrente semanal
	IsRecurringWeekly      bool   `json:"is_recurring_weekly,omitempty"`
	RecurringReservationID string `json:"recurring_reservation_id,omitempty"`
	// Duración del bloque reservado. 0 o 60 implican 1 hora.
	DurationMinutes int `json:"duration_minutes,omitempty"`
}

type CourtScheduleResponse struct {
	ID       primitive.ObjectID      `json:"id"`
	Name     string                  `json:"name"`
	Category domain.SpaceCategory    `json:"category,omitempty"`
	ImageURL string                  `json:"image_url,omitempty"`
	Schedule []EnrichedCourtSchedule `json:"schedule"`
}

func (uc *SportCenterUseCase) FindByID(ctx context.Context, id primitive.ObjectID) (*domain.SportCenter, error) {
	return uc.repo.FindByID(ctx, id)
}

func (uc *SportCenterUseCase) FindBySlug(ctx context.Context, slug string) (*domain.SportCenter, error) {
	center, err := uc.repo.FindBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}
	if center != nil {
		center.ServiceFeePercent = ServiceFeePercent(center)
	}
	return center, nil
}

// googlePlaceIDUpdater es opcional para no ampliar SportCenterRepository.
type googlePlaceIDUpdater interface {
	UpdateGooglePlaceID(ctx context.Context, id primitive.ObjectID, placeID string) error
}

var googlePlaceIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{10,200}$`)

var ErrInvalidGooglePlaceID = errors.New("google_place_id inválido")

// UpdateGooglePlaceID valida y persiste el Place ID de Google del centro.
func (uc *SportCenterUseCase) UpdateGooglePlaceID(ctx context.Context, id primitive.ObjectID, placeID string) error {
	placeID = strings.TrimSpace(placeID)
	if placeID != "" && !googlePlaceIDPattern.MatchString(placeID) {
		return ErrInvalidGooglePlaceID
	}
	u, ok := uc.repo.(googlePlaceIDUpdater)
	if !ok {
		return errors.New("el repositorio no soporta google_place_id")
	}
	return u.UpdateGooglePlaceID(ctx, id, placeID)
}

func (uc *SportCenterUseCase) UpdateSettings(ctx context.Context, id primitive.ObjectID, slug *string, cancellationHours *int, retentionPercent *int, partialPaymentEnabled *bool, partialPaymentPercent *int, imageURL *string, marketplaceFeePercent *int, branding *domain.SportCenterBranding, address *string, city *string, coordinates *domain.Coordinates, paymentMode *string) error {
	if marketplaceFeePercent != nil {
		if err := validateCommissionRate(*marketplaceFeePercent); err != nil {
			return err
		}
	}
	if paymentMode != nil && !isValidPaymentMode(*paymentMode) {
		return ErrInvalidPaymentMode
	}

	center, err := uc.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}

	modeChanged := paymentMode != nil && *paymentMode != center.PaymentMode

	// Al desactivar el cobro online se eliminan las credenciales de Mercado
	// Pago del centro. Se hace antes de persistir la modalidad para no dejar
	// un centro en "solo reservas" con la cuenta todavía conectada.
	if modeChanged && *paymentMode == PaymentModePayAtCenter && uc.mpDisconnector != nil {
		if err := uc.mpDisconnector.DisconnectByCenterID(ctx, id); err != nil {
			log.Printf("[MP] Error disconnecting Mercado Pago for center %s: %v", id.Hex(), err)
			return err
		}
		log.Printf("[MP] Mercado Pago credentials removed for center %s", id.Hex())
	}

	err = uc.repo.UpdateSettings(ctx, id, slug, cancellationHours, retentionPercent, partialPaymentEnabled, partialPaymentPercent, imageURL, marketplaceFeePercent, branding, address, city, coordinates, paymentMode)
	if err != nil {
		return err
	}

	// El pago parcial se propaga siempre a todas las franjas (no solo cuando
	// cambia el flag del centro) para corregir franjas que quedaron con un valor
	// propio desfasado.
	if partialPaymentEnabled != nil {
		uc.syncPartialPaymentSlots(ctx, id, *partialPaymentEnabled)
	}

	// La modalidad comercial define si las franjas exigen pago online. Al
	// cambiarla hay que alinear los horarios ya materializados; de lo
	// contrario el booking público seguiría mostrando (o ocultando) Mercado
	// Pago con los flags antiguos.
	if modeChanged {
		paymentRequired := *paymentMode == PaymentModePayOnline
		if uc.ruleRepo != nil {
			synced, err := uc.ruleRepo.SyncPaymentModeSlots(ctx, id, paymentRequired)
			if err != nil {
				log.Printf("[SYNC] Error syncing schedule rule slots for payment mode: %v", err)
			} else {
				log.Printf("[SYNC] Synced %d schedule rules with payment_required = %v", synced, paymentRequired)
			}
		}
		if uc.courtRepo != nil {
			synced, err := uc.courtRepo.SyncPaymentModeSlots(ctx, id, paymentRequired)
			if err != nil {
				log.Printf("[SYNC] Error syncing legacy court slots for payment mode: %v", err)
			} else {
				log.Printf("[SYNC] Synced %d courts with payment_required = %v", synced, paymentRequired)
			}
		}
	}

	return nil
}

func (uc *SportCenterUseCase) GetSportCenterSchedules(ctx context.Context, centerID primitive.ObjectID, date time.Time, all bool) ([]CourtScheduleResponse, error) {
	loc := domain.GetSantiagoLocation()
	searchDate := domain.SantiagoCivilDate(date)
	dayOfWeek := int(searchDate.Weekday())
	feeCenter, _ := uc.repo.FindByID(ctx, centerID)

	// Las consultas son independientes entre sí. Se lanzan en paralelo para
	// pagar una sola vez la latencia de la base de datos en lugar de sumar
	// 3 consultas base + 3 por espacio.
	var (
		courts                []domain.Court
		allBookings           []domain.Booking
		recurringReservations []domain.RecurringReservation
		scheduleData          *CenterScheduleData
	)

	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() error {
		var err error
		courts, err = uc.courtRepo.FindByCenterID(gctx, centerID)
		return err
	})
	// Buscar TODOS los bookings confirmados para este centro y fecha específica en una sola consulta
	g.Go(func() error {
		allBookings, _ = uc.bookingRepo.FindBySportCenterAndDate(gctx, centerID, searchDate)
		return nil
	})
	if uc.recurringReservationRepo != nil {
		g.Go(func() error {
			recurringReservations, _ = uc.recurringReservationRepo.FindByCenterIDAndDayOfWeek(gctx, centerID, dayOfWeek)
			return nil
		})
	}
	if uc.scheduleResolver != nil {
		g.Go(func() error {
			// Si falla, se degrada al horario legacy (spaces.schedule).
			scheduleData, _ = uc.scheduleResolver.LoadCenterScheduleData(gctx, centerID, searchDate)
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}

	baseSlotsByCourt := uc.baseSlotsByCourt(courts, scheduleData, searchDate)

	// Agrupar bookings por CourtID para acceso rápido
	bookingsByCourt := make(map[primitive.ObjectID]map[int]*primitive.ObjectID)
	for _, b := range allBookings {
		if bookingsByCourt[b.CourtID] == nil {
			bookingsByCourt[b.CourtID] = make(map[int]*primitive.ObjectID)
		}
		key := b.Hour*60 + b.Minutes
		bookingCopy := b
		bookingsByCourt[b.CourtID][key] = &bookingCopy.ID
	}

	// Agrupar reservas recurrentes por courtID y hora (filtrar por día de la semana)
	recurringByCourt := make(map[primitive.ObjectID]map[int]*domain.RecurringReservation)
	for i := range recurringReservations {
		r := &recurringReservations[i]
		if r.Status != domain.RecurringReservationStatusActive {
			continue
		}
		// Solo incluir si coincide el día de la semana
		if r.DayOfWeek != dayOfWeek {
			continue
		}
		if recurringByCourt[r.CourtID] == nil {
			recurringByCourt[r.CourtID] = make(map[int]*domain.RecurringReservation)
		}
		key := r.Hour*60 + r.Minutes
		recurringByCourt[r.CourtID][key] = r
	}

	nowInLoc := time.Now().In(loc)

	result := []CourtScheduleResponse{}
	for _, court := range courts {
		bookedHours := bookingsByCourt[court.ID]
		if bookedHours == nil {
			bookedHours = make(map[int]*primitive.ObjectID)
		}

		recurringHours := recurringByCourt[court.ID]

		baseSlots := baseSlotsByCourt[court.ID]

		// Recolectar todos los slots primero para detectar overlaps
		allSlots := []struct {
			slot     domain.CourtSchedule
			startMin int
			endMin   int
		}{}

		for _, s := range baseSlots {
			// Filtrar por day_of_week si está definido
			if s.DayOfWeek != nil && *s.DayOfWeek != dayOfWeek {
				continue // Skip slots that don't match the current day of week
			}

			// Calcular minutos de inicio y fin del slot (asumiendo duración de 1 hora)
			startMin := s.Hour*60 + s.Minutes
			endMin := startMin + 60 // Duración de 1 hora

			allSlots = append(allSlots, struct {
				slot     domain.CourtSchedule
				startMin int
				endMin   int
			}{s, startMin, endMin})
		}

		// Crear set de slots que tienen overlapping (no disponibles)
		// Regla: slots específicos (day_of_week != nil) nunca se bloquean
		// Slots generales (day_of_week == nil) se bloquean si overlapan con específicos
		blockedSlots := make(map[int]map[int]bool)

		for i := range allSlots {
			for j := i + 1; j < len(allSlots); j++ {
				slotA := allSlots[i]
				slotB := allSlots[j]

				if !(slotA.startMin < slotB.endMin && slotB.startMin < slotA.endMin) {
					continue
				}

				// Si A es específico, bloquear B si es general
				if slotA.slot.DayOfWeek != nil {
					if slotB.slot.DayOfWeek == nil {
						if blockedSlots[slotB.slot.Hour] == nil {
							blockedSlots[slotB.slot.Hour] = make(map[int]bool)
						}
						blockedSlots[slotB.slot.Hour][slotB.slot.Minutes] = true
					}
					continue
				}

				// Si B es específico, bloquear A si es general
				if slotB.slot.DayOfWeek != nil {
					if slotA.slot.DayOfWeek == nil {
						if blockedSlots[slotA.slot.Hour] == nil {
							blockedSlots[slotA.slot.Hour] = make(map[int]bool)
						}
						blockedSlots[slotA.slot.Hour][slotA.slot.Minutes] = true
					}
					continue
				}

				// Ambos generales, bloquear ambos
				if blockedSlots[slotA.slot.Hour] == nil {
					blockedSlots[slotA.slot.Hour] = make(map[int]bool)
				}
				blockedSlots[slotA.slot.Hour][slotA.slot.Minutes] = true

				if blockedSlots[slotB.slot.Hour] == nil {
					blockedSlots[slotB.slot.Hour] = make(map[int]bool)
				}
				blockedSlots[slotB.slot.Hour][slotB.slot.Minutes] = true
			}
		}

		schedules := []EnrichedCourtSchedule{}
		for _, s := range baseSlots {
			// Filtrar por day_of_week si está definido
			if s.DayOfWeek != nil && *s.DayOfWeek != dayOfWeek {
				continue
			}

			// Skip slots que tienen overlap con otro slot
			// Si el slot es específico (day_of_week != nil), siempre se muestra
			if s.DayOfWeek != nil {
			} else if blockedSlots[s.Hour] != nil && blockedSlots[s.Hour][s.Minutes] {
				continue
			}

			sch := EnrichedCourtSchedule{
				Hour:            s.Hour,
				Minutes:         s.Minutes,
				Price:           s.Price,
				Status:          s.Status,
				PaymentRequired: s.PaymentRequired,
				PaymentOptional: s.PaymentOptional,
			}

			// Agregar partial_payment_enabled del slot
			if s.PartialPaymentEnabled != nil {
				sch.PartialPaymentEnabled = s.PartialPaymentEnabled
			}

			// Check if slot has already passed
			// Forcing Chile timezone comparison to match the user's local experience
			slotTime := time.Date(date.Year(), date.Month(), date.Day(), s.Hour, s.Minutes, 0, 0, loc)
			slotKey := s.Hour*60 + s.Minutes
			if slotTime.Before(nowInLoc) && sch.Status == "available" {
				sch.Status = "passed"
			}

			// Check for recurring reservation (excludes cancelled dates)
			if rec, exists := recurringHours[slotKey]; exists && rec != nil && rec.CoversDate(searchDate) && !rec.IsDateCancelled(searchDate) {
				if slotTime.Before(nowInLoc) {
					sch.Status = "passed"
				} else {
					sch.Status = "unavailable" // Reservado semanalmente
				}
			}
			if bID, exists := bookedHours[slotKey]; exists {
				sch.Status = "booked"
				sch.BookingID = bID

				// Obtener info básica de pago si existe la reserva
				for _, b := range allBookings {
					if b.ID == *bID {
						sch.IsPartialPayment = b.IsPartialPayment
						sch.PaidAmount = b.PaidAmount
						sch.PendingAmount = b.PendingAmount
						sch.ServiceFeeAmount = b.EffectiveServiceFee(feeCenter)
						sch.PartialPaymentPaid = b.PartialPaymentPaid
						break
					}
				}
			}

			if all || (sch.Status == "available") {
				schedules = append(schedules, sch)
			}
		}

		if schedules == nil {
			schedules = []EnrichedCourtSchedule{}
		}

		result = append(result, CourtScheduleResponse{
			ID:       court.ID,
			Name:     court.Name,
			ImageURL: court.ImageURL,
			Schedule: schedules,
		})
	}

	return result, nil
}

// GetSportCenterSchedulesWithBookingDetails retorna schedules enriquecidos
// con información del cliente (nombre, email, teléfono y código de reserva)
// para un centro y fecha específica. Solo incluye información de reservas
// confirmadas. También incluye información de reservas recurrentes semanales.
func (uc *SportCenterUseCase) GetSportCenterSchedulesWithBookingDetails(ctx context.Context, centerID primitive.ObjectID, date time.Time, all bool) ([]CourtScheduleResponse, error) {
	return uc.schedulesWithDetailsForDate(ctx, centerID, date, all)
}

// CourtScheduleByDate agrupa los schedules de las canchas de un centro para una
// fecha concreta. Se usa en la respuesta por rango de fechas.
type CourtScheduleByDate struct {
	Date   string                  `json:"date"`
	Courts []CourtScheduleResponse `json:"courts"`
}

// GetSportCenterSchedulesWithBookingDetailsRange retorna schedules enriquecidos
// con información del cliente para cada fecha dentro de [from, to]. El resultado
// es un slice ordenado ascendentemente por fecha.
func (uc *SportCenterUseCase) GetSportCenterSchedulesWithBookingDetailsRange(ctx context.Context, centerID primitive.ObjectID, from, to time.Time, all bool) ([]CourtScheduleByDate, error) {
	loc := domain.GetSantiagoLocation()
	start := time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, loc)
	end := time.Date(to.Year(), to.Month(), to.Day(), 0, 0, 0, 0, loc)

	if end.Before(start) {
		return nil, fmt.Errorf("invalid date range: from is after to")
	}

	// Limitar el rango para evitar peticiones excesivas a la base de datos.
	const maxDays = 62
	if days := int(end.Sub(start).Hours()/24) + 1; days > maxDays {
		end = start.AddDate(0, 0, maxDays-1)
	}

	totalDays := int(end.Sub(start).Hours()/24) + 1
	results := make([]CourtScheduleByDate, totalDays)

	// Concurrencia acotada: procesa varias fechas en paralelo sin saturar la BD.
	sem := make(chan struct{}, 8)
	g, ctx := errgroup.WithContext(ctx)

	for i := 0; i < totalDays; i++ {
		i := i
		day := start.AddDate(0, 0, i)
		g.Go(func() error {
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				return ctx.Err()
			}

			courts, err := uc.schedulesWithDetailsForDate(ctx, centerID, day, all)
			if err != nil {
				return err
			}
			results[i] = CourtScheduleByDate{
				Date:   day.Format("2006-01-02"),
				Courts: courts,
			}
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return nil, err
	}
	return results, nil
}

// schedulesWithDetailsForDate construye los schedules enriquecidos para una
// fecha específica. Solo incluye información de reservas confirmadas y de
// reservas recurrentes semanales.
func (uc *SportCenterUseCase) schedulesWithDetailsForDate(ctx context.Context, centerID primitive.ObjectID, date time.Time, all bool) ([]CourtScheduleResponse, error) {
	loc := domain.GetSantiagoLocation()
	searchDate := domain.SantiagoCivilDate(date)
	dayOfWeek := int(searchDate.Weekday())
	feeCenter, _ := uc.repo.FindByID(ctx, centerID)

	var courts []domain.Court
	var allBookings []domain.Booking
	var recurringReservations []domain.RecurringReservation
	var scheduleData *CenterScheduleData

	g, gctx := errgroup.WithContext(ctx)

	// Fetch courts
	g.Go(func() error {
		var err error
		courts, err = uc.courtRepo.FindAllByCenterID(gctx, centerID)
		return err
	})

	// Fetch bookings
	g.Go(func() error {
		var err error
		allBookings, err = uc.bookingRepo.FindBySportCenterAndDate(gctx, centerID, searchDate)
		return err
	})

	// Fetch recurring reservations
	if uc.recurringReservationRepo != nil {
		g.Go(func() error {
			var err error
			recurringReservations, err = uc.recurringReservationRepo.FindByCenterIDAndDayOfWeek(gctx, centerID, dayOfWeek)
			return err
		})
	}

	// Reglas, excepciones y bloqueos del centro en 3 consultas, no 3 por espacio.
	if uc.scheduleResolver != nil {
		g.Go(func() error {
			// Si falla, se degrada al horario legacy (spaces.schedule).
			scheduleData, _ = uc.scheduleResolver.LoadCenterScheduleData(gctx, centerID, searchDate)
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return nil, err
	}

	baseSlotsByCourt := uc.baseSlotsByCourt(courts, scheduleData, searchDate)

	holdsByCourt := uc.activeHoldsByCourt(ctx, courts, searchDate)

	activeHoldsMap := make(map[primitive.ObjectID]map[int]*domain.SlotHold)
	for _, court := range courts {
		holds := holdsByCourt[court.ID]
		if len(holds) > 0 {
			activeHoldsMap[court.ID] = make(map[int]*domain.SlotHold)
			for i := range holds {
				key := holds[i].Hour*60 + holds[i].Minutes
				holdCopy := holds[i]
				activeHoldsMap[court.ID][key] = &holdCopy
			}
		}
	}

	// Agrupar bookings por CourtID y hora (en minutos)
	bookingsByCourt := make(map[primitive.ObjectID]map[int]*domain.Booking)
	for _, b := range allBookings {
		// Incluir confirmadas y activas (reservas de tipo serie/bloqueos permanentes)
		if b.Status != domain.BookingStatusConfirmed && b.Status != "active" {
			continue
		}
		if bookingsByCourt[b.CourtID] == nil {
			bookingsByCourt[b.CourtID] = make(map[int]*domain.Booking)
		}
		// Usar hour*60 + minutes como clave para considerar horas personalizadas como 19:30
		key := b.Hour*60 + b.Minutes
		bookingCopy := b
		bookingsByCourt[b.CourtID][key] = &bookingCopy
	}

	log.Printf("[GetSportCenterSchedulesWithBookingDetails] centerID=%s, date=%s, dayOfWeek=%d, totalRecurringReservations=%d",
		centerID.Hex(), searchDate.Format("2006-01-02"), dayOfWeek, len(recurringReservations))

	// Agrupar reservas recurrentes por courtID, hora (en minutos) y día de la semana
	recurringByCourt := make(map[primitive.ObjectID]map[int]*domain.RecurringReservation)
	for i := range recurringReservations {
		r := &recurringReservations[i]
		if r.Status != domain.RecurringReservationStatusActive {
			continue
		}
		if recurringByCourt[r.CourtID] == nil {
			recurringByCourt[r.CourtID] = make(map[int]*domain.RecurringReservation)
		}
		// Usar hour*60 + minutes como clave para considerar horas personalizadas como 19:30
		key := r.Hour*60 + r.Minutes
		recurringByCourt[r.CourtID][key] = r
	}

	nowInLoc := time.Now().In(loc)

	result := []CourtScheduleResponse{}
	for _, court := range courts {
		bookedHours := bookingsByCourt[court.ID]
		if bookedHours == nil {
			bookedHours = make(map[int]*domain.Booking)
		}

		recurringHours := recurringByCourt[court.ID]
		if recurringHours == nil {
			recurringHours = make(map[int]*domain.RecurringReservation)
		}

		baseSlots := baseSlotsByCourt[court.ID]

		// Recolectar todos los slots primero para detectar overlaps
		allSlots := []struct {
			slot     domain.CourtSchedule
			startMin int
			endMin   int
		}{}

		for _, s := range baseSlots {
			// Filtrar por day_of_week si está definido
			if s.DayOfWeek != nil && *s.DayOfWeek != dayOfWeek {
				continue
			}

			startMin := s.Hour*60 + s.Minutes
			endMin := startMin + 60

			allSlots = append(allSlots, struct {
				slot     domain.CourtSchedule
				startMin int
				endMin   int
			}{s, startMin, endMin})
		}

		// Detectar overlaps
		blockedSlots := make(map[int]map[int]bool)
		for i := range allSlots {
			for j := i + 1; j < len(allSlots); j++ {
				slotA := allSlots[i]
				slotB := allSlots[j]

				if !(slotA.startMin < slotB.endMin && slotB.startMin < slotA.endMin) {
					continue
				}

				if slotA.slot.DayOfWeek != nil {
					if slotB.slot.DayOfWeek == nil {
						if blockedSlots[slotB.slot.Hour] == nil {
							blockedSlots[slotB.slot.Hour] = make(map[int]bool)
						}
						blockedSlots[slotB.slot.Hour][slotB.slot.Minutes] = true
					}
					continue
				}

				if slotB.slot.DayOfWeek != nil {
					if slotA.slot.DayOfWeek == nil {
						if blockedSlots[slotA.slot.Hour] == nil {
							blockedSlots[slotA.slot.Hour] = make(map[int]bool)
						}
						blockedSlots[slotA.slot.Hour][slotA.slot.Minutes] = true
					}
					continue
				}

				if blockedSlots[slotA.slot.Hour] == nil {
					blockedSlots[slotA.slot.Hour] = make(map[int]bool)
				}
				blockedSlots[slotA.slot.Hour][slotA.slot.Minutes] = true

				if blockedSlots[slotB.slot.Hour] == nil {
					blockedSlots[slotB.slot.Hour] = make(map[int]bool)
				}
				blockedSlots[slotB.slot.Hour][slotB.slot.Minutes] = true
			}
		}

		schedules := []EnrichedCourtSchedule{}
		for _, s := range baseSlots {
			if s.DayOfWeek != nil && *s.DayOfWeek != dayOfWeek {
				continue
			}

			if s.DayOfWeek == nil && blockedSlots[s.Hour] != nil && blockedSlots[s.Hour][s.Minutes] {
				continue
			}

			sch := EnrichedCourtSchedule{
				Hour:            s.Hour,
				Minutes:         s.Minutes,
				Price:           s.Price,
				Status:          s.Status,
				PaymentRequired: s.PaymentRequired,
				PaymentOptional: s.PaymentOptional,
			}

			slotTime := time.Date(date.Year(), date.Month(), date.Day(), s.Hour, s.Minutes, 0, 0, loc)
			if court.IsFacility() {
				// Una facility de día completo sigue vigente hasta el fin de su día.
				slotTime = slotTime.AddDate(0, 0, 1)
				sch.DurationMinutes = facilityDayMinutes
			}
			if slotTime.Before(nowInLoc) && sch.Status == "available" {
				sch.Status = "passed"
			}

			slotKey := s.Hour*60 + s.Minutes
			if recurring, exists := recurringHours[slotKey]; exists && recurring != nil && recurring.CoversDate(searchDate) && !recurring.IsDateCancelled(searchDate) {
				sch.IsRecurringWeekly = true
				sch.RecurringReservationID = recurring.ID.Hex()
				sch.CustomerName = recurring.CustomerName
				sch.CustomerPhone = recurring.CustomerPhone
				sch.Price = recurring.Price
				sch.DurationMinutes = recurring.DurationMinutes
				if sch.DurationMinutes <= 0 {
					sch.DurationMinutes = 60
				}
				if _, hasBooking := bookedHours[slotKey]; !hasBooking {
					if slotTime.Before(nowInLoc) {
						sch.Status = "passed_booked"
					} else {
						sch.Status = "recurring_booked"
						sch.PaymentMethod = "presential"
					}
				}
			}

			if b, exists := bookedHours[slotKey]; exists && b != nil {
				sch.Status = "booked"
				if slotTime.Before(nowInLoc) {
					sch.Status = "passed_booked"
				}
				sch.BookingID = &b.ID
				sch.SeriesID = b.SeriesID
				if b.GuestDetails != nil {
					sch.CustomerName = b.GuestDetails.Name
					sch.CustomerEmail = b.GuestDetails.Email
					sch.CustomerPhone = b.GuestDetails.Phone
				} else {
					sch.CustomerName = b.CustomerName
					sch.CustomerEmail = ""
					sch.CustomerPhone = b.CustomerPhone
				}
				sch.BookingCode = b.BookingCode
				sch.PaymentMethod = b.PaymentMethod
				sch.IsPartialPayment = b.IsPartialPayment
				sch.PaidAmount = b.PaidAmount
				sch.PendingAmount = b.PendingAmount
				sch.ServiceFeeAmount = b.EffectiveServiceFee(feeCenter)
				sch.PartialPaymentPaid = b.PartialPaymentPaid
				sch.DurationMinutes = b.DurationMinutes
				if sch.DurationMinutes <= 0 {
					sch.DurationMinutes = 60
				}
				if b.PaymentMethod == "internal" {
					if b.GuestDetails != nil && b.GuestDetails.Name != "" {
						sch.PaymentMethod = "internal_reservation"
					} else {
						sch.PaymentMethod = "internal_block"
					}
				}
			}

			if sch.Status == "available" {
				if courtHolds, hasHolds := activeHoldsMap[court.ID]; hasHolds {
					if h, held := courtHolds[slotKey]; held && time.Now().Before(h.ExpiresAt) {
						sch.Status = "reserved"
					}
				}
			}

			if all || (sch.Status == "available" || sch.Status == "booked" || sch.Status == "passed_booked" || sch.Status == "closed" || sch.Status == "passed" || sch.Status == "recurring_booked") {
				schedules = append(schedules, sch)
			}
		}

		if schedules == nil {
			schedules = []EnrichedCourtSchedule{}
		}

		result = append(result, CourtScheduleResponse{
			ID:       court.ID,
			Name:     court.Name,
			Category: court.Category,
			ImageURL: court.ImageURL,
			Schedule: schedules,
		})
	}
	return result, nil
}

func NewSportCenterUseCase(repo SportCenterRepository, courtRepo CourtRepository, userRepo UserRepository, bookingRepo BookingRepository, holdRepo SlotHoldRepository, recurringRepo RecurringReservationRepository, spaceRepo SpaceRepository, ruleRepo ScheduleRuleRepository) *SportCenterUseCase {
	return &SportCenterUseCase{
		repo:                     repo,
		courtRepo:                courtRepo,
		userRepo:                 userRepo,
		bookingRepo:              bookingRepo,
		holdRepo:                 holdRepo,
		recurringReservationRepo: recurringRepo,
		spaceRepo:                spaceRepo,
		ruleRepo:                 ruleRepo,
	}
}

// SetScheduleResolver inyecta el resolver de disponibilidad basado en reglas.
func (uc *SportCenterUseCase) SetScheduleResolver(resolver *ScheduleResolver) {
	uc.scheduleResolver = resolver
}

// slotHoldsBatchFinder es la variante por lote de SlotHoldRepository. Se
// descubre por type assertion para no obligar a todos los dobles de prueba a
// implementarla.
type slotHoldsBatchFinder interface {
	FindActiveByCourtIDsAndDate(ctx context.Context, courtIDs []primitive.ObjectID, date time.Time) ([]domain.SlotHold, error)
}

// baseSlotsByCourt resuelve las franjas base de todos los espacios del centro a
// partir de los datos de reglas ya cargados. Sin reglas (o si la carga falló)
// usa el horario legacy guardado en el espacio.
func (uc *SportCenterUseCase) baseSlotsByCourt(courts []domain.Court, data *CenterScheduleData, searchDate time.Time) map[primitive.ObjectID][]domain.CourtSchedule {
	out := make(map[primitive.ObjectID][]domain.CourtSchedule, len(courts))
	for _, court := range courts {
		resolved := data.Resolve(court.ID)
		if court.IsFacility() {
			out[court.ID] = facilityBaseSlots(&court, resolved)
			continue
		}
		out[court.ID] = courtBaseSlots(&court, resolved)
	}
	return out
}

// courtBaseSlots expande las franjas resueltas a slots reservables de 60 min.
// Si el espacio no tiene reglas se mantiene el modelo legacy.
func courtBaseSlots(court *domain.Court, resolved *ResolvedSchedule) []domain.CourtSchedule {
	if resolved == nil || !resolved.HasRules {
		return court.Schedule
	}

	if resolved.Exception != nil && resolved.Exception.Type == domain.ScheduleExceptionClosed {
		return []domain.CourtSchedule{}
	}

	slots := expandFranjasToSlots(resolved.Franjas)
	if len(resolved.Blocks) > 0 {
		slots = applyBlocksToSlots(slots, resolved.Blocks)
	}
	return slots
}

// facilityBaseSlots retorna el bloque único de día completo de una facility
// (quincho/sede/piscina) para la fecha: libre, o "closed" si el día está
// bloqueado por el administrador. Un día cerrado por excepción no tiene bloque.
func facilityBaseSlots(court *domain.Court, resolved *ResolvedSchedule) []domain.CourtSchedule {
	status := "available"
	if resolved != nil {
		if resolved.Exception != nil && resolved.Exception.Type == domain.ScheduleExceptionClosed {
			return []domain.CourtSchedule{}
		}
		if len(resolved.Blocks) > 0 {
			status = "closed"
		}
	}
	return []domain.CourtSchedule{{Hour: 0, Minutes: 0, Price: court.DayPrice(), Status: status}}
}

// activeHoldsByCourt agrupa los holds vigentes de todos los espacios del centro.
// Usa una sola consulta cuando el repositorio lo soporta (en vez de una por
// espacio).
func (uc *SportCenterUseCase) activeHoldsByCourt(ctx context.Context, courts []domain.Court, searchDate time.Time) map[primitive.ObjectID][]domain.SlotHold {
	out := make(map[primitive.ObjectID][]domain.SlotHold, len(courts))
	if len(courts) == 0 {
		return out
	}
	if batch, ok := uc.holdRepo.(slotHoldsBatchFinder); ok {
		ids := make([]primitive.ObjectID, 0, len(courts))
		for _, court := range courts {
			ids = append(ids, court.ID)
		}
		holds, err := batch.FindActiveByCourtIDsAndDate(ctx, ids, searchDate)
		if err == nil {
			for _, hold := range holds {
				out[hold.CourtID] = append(out[hold.CourtID], hold)
			}
			return out
		}
	}
	for _, court := range courts {
		holds, _ := uc.holdRepo.FindActiveByCourtAndDate(ctx, court.ID, searchDate)
		out[court.ID] = holds
	}
	return out
}

// expandFranjasToSlots expande franjas en bloques reservables de 60 minutos
// dentro de [start, end). Mantiene el precio fijo y las reglas de pago de la
// franja. El frontend con duración libre (fase posterior) consumirá las
// franjas directamente; esta expansión conserva el contrato actual de slots.
func expandFranjasToSlots(franjas []domain.ScheduleRuleSlot) []domain.CourtSchedule {
	var slots []domain.CourtSchedule
	for _, f := range franjas {
		start, err := timeToMinutes(f.StartTime)
		if err != nil {
			continue
		}
		end, err := timeToMinutes(f.EndTime)
		if err != nil {
			continue
		}
		for t := start; t+60 <= end; t += 60 {
			slots = append(slots, domain.CourtSchedule{
				Hour:                  t / 60,
				Minutes:               t % 60,
				Price:                 f.Price,
				Status:                "available",
				PaymentRequired:       f.PaymentRequired,
				PaymentOptional:       f.PaymentOptional,
				PartialPaymentEnabled: f.PartialPaymentEnabled,
			})
		}
	}
	return slots
}

// applyBlocksToSlots marca como "closed" los slots que solapan con un bloqueo.
func applyBlocksToSlots(slots []domain.CourtSchedule, blocks []domain.Block) []domain.CourtSchedule {
	type iv struct{ s, e int }
	var bis []iv
	for _, b := range blocks {
		s, err := timeToMinutes(b.StartTime)
		if err != nil {
			continue
		}
		e, err := timeToMinutes(b.EndTime)
		if err != nil {
			continue
		}
		bis = append(bis, iv{s, e})
	}

	out := make([]domain.CourtSchedule, 0, len(slots))
	for _, sl := range slots {
		ss := sl.Hour*60 + sl.Minutes
		se := ss + 60
		blocked := false
		for _, bi := range bis {
			if ss < bi.e && bi.s < se {
				blocked = true
				break
			}
		}
		if blocked {
			sl.Status = "closed"
		}
		out = append(out, sl)
	}
	return out
}

func (uc *SportCenterUseCase) CreateSportCenter(ctx context.Context, center *domain.SportCenter) error {
	if center.Timezone != "" {
		if _, err := domain.LoadTimezone(center.Timezone); err != nil {
			return err
		}
	}
	if center.Slug != "" {
		existing, _ := uc.repo.FindBySlug(ctx, center.Slug)
		if existing != nil {
			return fmt.Errorf("el subdominio '%s' ya está en uso", center.Slug)
		}
	}
	center.CreatedAt = time.Now()
	center.UpdatedAt = time.Now()
	return uc.repo.Create(ctx, center)
}

// CreateSportCenterOnboard crea el centro deportivo durante el onboarding.
// La ciudad y las coordenadas las determina el frontend al seleccionar una
// sugerencia de Mapbox y llegan ya resueltas; lat/lng en 0 significa que no
// hay ubicación disponible y el centro se guarda sin coordenadas.
func (uc *SportCenterUseCase) CreateSportCenterOnboard(ctx context.Context, name, rut, address, slugInput, adminEmail, auth0UserID, city string, lat, lng float64) (*domain.SportCenter, error) {
	// Validate RUT format and check digit
	if !validateRUT(rut) {
		return nil, fmt.Errorf("RUT inválido: %s", rut)
	}

	// Validate and normalize admin email (1 email = 1 centro)
	adminEmail = normalizeEmail(adminEmail)
	if adminEmail != "" && !isValidEmail(adminEmail) {
		return nil, fmt.Errorf("correo inválido: %s", adminEmail)
	}

	// Generate slug if not provided
	var slug string
	if slugInput != "" {
		slug = slugInput
	} else {
		slug = generateSlug(name)
	}

	// Check slug uniqueness. Con Mongo real, un slug libre devuelve
	// mongo.ErrNoDocuments: no es un error, significa "disponible".
	existingBySlug, err := uc.repo.FindBySlug(ctx, slug)
	if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
		return nil, fmt.Errorf("error al verificar slug único: %v", err)
	}
	if existingBySlug != nil {
		return nil, fmt.Errorf("el slug '%s' ya está en uso", slug)
	}

	// Check nombre + RUT uniqueness (mismo tratamiento de not-found).
	existingByNameAndRUT, err := uc.repo.FindByNameAndRUT(ctx, name, rut)
	if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
		return nil, fmt.Errorf("error al verificar nombre+RUT: %v", err)
	}
	if existingByNameAndRUT != nil {
		return nil, fmt.Errorf("ya existe un centro deportivo con el nombre '%s' y RUT '%s'", name, rut)
	}

	// Check admin email uniqueness.
	if adminEmail != "" {
		existingByEmail, err := uc.repo.FindByAdminEmail(ctx, adminEmail)
		if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
			return nil, fmt.Errorf("error al verificar correo único: %v", err)
		}
		if existingByEmail != nil {
			return nil, fmt.Errorf("correo ya registrado")
		}
	}

	now := time.Now()

	var users []string
	if auth0UserID != "" {
		users = []string{auth0UserID}
	}

	// Set city and coordinates on the center.
	center := &domain.SportCenter{
		Name:              name,
		Slug:              slug,
		Address:           address,
		City:              city,
		Timezone:          domain.SantiagoTimezone,
		Rut:               rut,
		AdminEmail:        adminEmail,
		Users:             users,
		CancellationHours: 24, // default value
		RetentionPercent:  10, // default value
		OnboardingStatus:  "pending",
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	// Con el modelo comercial activo, un centro nuevo nace sin publicar y
	// con la comisión por defecto; se publica con CommercialUseCase.Publish.
	if CommercialModelEnforced() {
		unpublished := false
		center.Commercial = &domain.Commercial{Published: &unpublished}
	}

	// If we got valid coordinates, store them as a GeoJSON point.
	if lat != 0 || lng != 0 {
		center.Coordinates = domain.Coordinates{Lat: lat, Lng: lng}
		center.Location = &domain.GeoJSONPoint{
			Type:        "Point",
			Coordinates: [2]float64{lng, lat}, // GeoJSON: [longitude, latitude]
		}
	}

	if err := uc.repo.Create(ctx, center); err != nil {
		return nil, fmt.Errorf("error al crear centro deportivo: %v", err)
	}

	return center, nil
}

// validateRUT valida el RUT chileno con dígito verificador módulo 11.
// Acepta el RUT con o sin separadores (puntos, guiones y espacios se ignoran).
// El cuerpo debe tener entre 7 y 8 dígitos; el DV es un dígito o K.
func validateRUT(rut string) bool {
	clean := strings.ToUpper(cleanRUT(rut))
	if len(clean) < 8 || len(clean) > 9 {
		return false
	}

	// El último carácter es el dígito verificador; el resto, el cuerpo.
	body := clean[:len(clean)-1]
	dv := clean[len(clean)-1]

	for _, c := range body {
		if c < '0' || c > '9' {
			return false
		}
	}
	if dv != 'K' && (dv < '0' || dv > '9') {
		return false
	}

	// Módulo 11: recorrer el cuerpo de derecha a izquierda con los factores
	// cíclicos 2..7; DV = 11 - (suma % 11), donde 11 se representa como '0'
	// y 10 como 'K'. Misma implementación de referencia que el frontend
	// (booking-sport-ui/src/utils/rut.ts).
	suma := 0
	factor := 2
	for i := len(body) - 1; i >= 0; i-- {
		suma += int(body[i]-'0') * factor
		if factor == 7 {
			factor = 2
		} else {
			factor++
		}
	}

	resto := 11 - (suma % 11)
	if resto == 11 {
		return dv == '0'
	} else if resto == 10 {
		return dv == 'K'
	}
	return dv == byte('0'+resto)
}

// cleanRUT remueve puntos, guiones y espacios de un RUT chileno
func cleanRUT(rut string) string {
	rut = strings.ReplaceAll(rut, ".", "")
	rut = strings.ReplaceAll(rut, "-", "")
	rut = strings.ReplaceAll(rut, " ", "")
	return rut
}

// normalizeEmail normaliza un correo: trim de espacios y minúsculas.
func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// isValidEmail valida el formato básico de un correo: algo@algo.tld sin
// espacios. Es una validación mínima; la verificación real la hace Auth0.
var emailRegex = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

func isValidEmail(email string) bool {
	return emailRegex.MatchString(email)
}

// generateSlug genera un slug a partir de un nombre:
// - minúsculas
// - guiones en lugar de espacios
// - sin acentos (ej: "Centro Deportivo Los Andes" → "centro-deportivo-los-andes")
func generateSlug(name string) string {
	// Convertir a minúsculas
	slug := strings.ToLower(name)
	// Reemplacer acentos
	slug = replaceAccents(slug)
	// Reemplazar espacios y múltiples caracteres no alfanuméricos por guión único
	slug = regexp.MustCompile(`[^a-z0-9]+`).ReplaceAllString(slug, "-")
	// Remover guiones al inicio y final
	slug = strings.Trim(slug, "-")
	return slug
}

// replaceAccents remueve acentos de una cadena
func replaceAccents(s string) string {
	replacements := map[rune]rune{
		'á': 'a', 'é': 'e', 'í': 'i', 'ó': 'o', 'ú': 'u',
		'Á': 'A', 'É': 'E', 'Í': 'I', 'Ó': 'O', 'Ú': 'U',
		'ñ': 'n', 'Ñ': 'N',
		'à': 'a', 'è': 'e', 'ì': 'i', 'ò': 'o', 'ù': 'u',
		'ä': 'a', 'ë': 'e', 'ï': 'i', 'ö': 'o', 'ü': 'u',
		'À': 'A', 'È': 'E', 'Ì': 'I', 'Ò': 'O', 'Ù': 'U',
	}
	var result strings.Builder
	for _, r := range s {
		if replacement, ok := replacements[r]; ok {
			result.WriteRune(replacement)
		} else {
			result.WriteRune(r)
		}
	}
	return result.String()
}

func (uc *SportCenterUseCase) UpdateSportCenter(ctx context.Context, id primitive.ObjectID, updatedCenter *domain.SportCenter) error {
	existing, err := uc.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}

	// Campos operativos del coordinador: sólo los cambia el comando de corte.
	updatedCenter.OccupancyAuthority = existing.OccupancyAuthority
	updatedCenter.OccupancyGeneration = existing.OccupancyGeneration
	// El modelo comercial (modalidad, suscripción, comisión, publicación) solo
	// cambia por CommercialUseCase; este PUT reemplaza el documento completo.
	updatedCenter.Commercial = existing.Commercial

	if updatedCenter.Timezone == "" {
		updatedCenter.Timezone = existing.Timezone
	} else if _, err := domain.LoadTimezone(updatedCenter.Timezone); err != nil {
		return err
	}

	updatedCenter.ID = existing.ID
	updatedCenter.CreatedAt = existing.CreatedAt
	updatedCenter.UpdatedAt = time.Now()

	return uc.repo.Update(ctx, updatedCenter)
}

func (uc *SportCenterUseCase) ListSportCenters(ctx context.Context) ([]domain.SportCenter, error) {
	return uc.repo.FindAll(ctx)
}

func (uc *SportCenterUseCase) ListCities(ctx context.Context) ([]string, error) {
	cities, err := uc.repo.GetCities(ctx)
	if err != nil {
		return nil, err
	}
	if cities == nil {
		cities = []string{}
	}
	return cities, nil
}

func (uc *SportCenterUseCase) ListSportCentersPaged(ctx context.Context, page, limit int, name, city string, date *time.Time, hour *int, lat, lng, radiusKm *float64) (*domain.PagedResponse, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	// La ciudad de priorización para destacados es la del filtro de ciudad (si viene).
	var priorityCity string
	if city != "" {
		priorityCity = city
	}

	centers, total, usedRadiusFallback, err := uc.repo.FindPaged(ctx, page, limit, name, city, date, hour, lat, lng, radiusKm, priorityCity)
	if err != nil {
		return nil, err
	}

	// Asegurar que centers sea un array vacío si es nil para el JSON
	if centers == nil {
		centers = []domain.SportCenter{}
	}

	for i := range centers {
		centers[i].ServiceFeePercent = ServiceFeePercent(&centers[i])
	}

	totalPages := int((total + int64(limit) - 1) / int64(limit))

	return &domain.PagedResponse{
		Data:               centers,
		Total:              total,
		Page:               page,
		Limit:              limit,
		TotalPages:         totalPages,
		UsedRadiusFallback: usedRadiusFallback,
	}, nil
}

// FindByUserID devuelve los centros deportivos asociados a un usuario (administrador)
func (uc *SportCenterUseCase) FindByUserID(ctx context.Context, userID string) ([]domain.SportCenter, error) {
	return uc.repo.FindByUserID(ctx, userID)
}

// FindByAdminEmail retorna el centro cuyo admin_email coincide con el correo
// dado, o nil si el correo no administra ningún centro. Lo usa el onboarding
// para bloquear registros de correos que ya pertenecen a un centro.
func (uc *SportCenterUseCase) FindByAdminEmail(ctx context.Context, email string) (*domain.SportCenter, error) {
	return uc.repo.FindByAdminEmail(ctx, normalizeEmail(email))
}

type UserUseCase struct {
	repo UserRepository
}

func NewUserUseCase(repo UserRepository) *UserUseCase {
	return &UserUseCase{repo: repo}
}

type CourtRepository interface {
	Create(ctx context.Context, court *domain.Court) error
	Update(ctx context.Context, court *domain.Court) error
	UpdateScheduleSlot(ctx context.Context, id primitive.ObjectID, slot domain.CourtSchedule) error
	Delete(ctx context.Context, id primitive.ObjectID) error
	FindByID(ctx context.Context, id primitive.ObjectID) (*domain.Court, error)
	FindByCenterID(ctx context.Context, centerID primitive.ObjectID) ([]domain.Court, error)
	// FindAnyByID resuelve cualquier espacio reservable (cancha, quincho, sede
	// o piscina); FindAllByCenterID lista todos los espacios habilitados.
	FindAnyByID(ctx context.Context, id primitive.ObjectID) (*domain.Court, error)
	FindAllByCenterID(ctx context.Context, centerID primitive.ObjectID) ([]domain.Court, error)
	FindAllPaged(ctx context.Context, page, limit int) ([]domain.Court, int64, error)
	SyncPartialPaymentSlots(ctx context.Context, centerID primitive.ObjectID, partialPaymentEnabled bool) (int64, error)
	// SyncPaymentModeSlots alinea el horario legacy del centro con su
	// modalidad comercial (pago online vs solo reservas).
	SyncPaymentModeSlots(ctx context.Context, centerID primitive.ObjectID, paymentRequired bool) (int64, error)
}

type CourtUseCase struct {
	repo        CourtRepository
	centerRepo  SportCenterRepository
	bookingRepo BookingRepository
}

func NewCourtUseCase(repo CourtRepository, centerRepo SportCenterRepository, bookingRepo BookingRepository) *CourtUseCase {
	return &CourtUseCase{repo: repo, centerRepo: centerRepo, bookingRepo: bookingRepo}
}

func (uc *CourtUseCase) CreateCourt(ctx context.Context, court *domain.Court) error {
	_, err := uc.centerRepo.FindByID(ctx, court.SportCenterID)
	if err != nil {
		return err
	}

	court.CreatedAt = time.Now()
	court.UpdatedAt = time.Now()
	return uc.repo.Create(ctx, court)
}

func (uc *CourtUseCase) CreateAdminCourt(ctx context.Context, court *domain.Court, userID string) error {
	center, err := uc.centerRepo.FindByID(ctx, court.SportCenterID)
	if err != nil {
		return err
	}

	isOwner := false
	for _, user := range center.Users {
		if user == userID {
			isOwner = true
			break
		}
	}
	if !isOwner {
		return fmt.Errorf("user is not authorized to create court for this sport center")
	}

	court.CreatedAt = time.Now()
	court.UpdatedAt = time.Now()
	return uc.repo.Create(ctx, court)
}

func (uc *CourtUseCase) UpdateAdminCourt(ctx context.Context, courtID primitive.ObjectID, updatedCourt *domain.Court, userID string) error {
	existing, err := uc.repo.FindByID(ctx, courtID)
	if err != nil {
		return err
	}

	center, err := uc.centerRepo.FindByID(ctx, existing.SportCenterID)
	if err != nil {
		return err
	}

	isOwner := false
	for _, user := range center.Users {
		if user == userID {
			isOwner = true
			break
		}
	}
	if !isOwner {
		return fmt.Errorf("user is not authorized to update court for this sport center")
	}

	existing.Name = updatedCourt.Name
	existing.Description = updatedCourt.Description
	existing.ImageURL = updatedCourt.ImageURL
	existing.YPosition = updatedCourt.YPosition
	existing.UpdatedAt = time.Now()

	return uc.repo.Update(ctx, existing)
}

func (uc *CourtUseCase) DeleteAdminCourt(ctx context.Context, courtID primitive.ObjectID, userID string) error {
	existing, err := uc.repo.FindByID(ctx, courtID)
	if err != nil {
		return err
	}

	center, err := uc.centerRepo.FindByID(ctx, existing.SportCenterID)
	if err != nil {
		return err
	}

	isOwner := false
	for _, user := range center.Users {
		if user == userID {
			isOwner = true
			break
		}
	}
	if !isOwner {
		return fmt.Errorf("user is not authorized to delete court for this sport center")
	}

	return uc.repo.Delete(ctx, courtID)
}

func (uc *CourtUseCase) ListCourtsPaged(ctx context.Context, page, limit int) (*domain.PagedResponse, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	courts, total, err := uc.repo.FindAllPaged(ctx, page, limit)
	if err != nil {
		return nil, err
	}

	if courts == nil {
		courts = []domain.Court{}
	}

	totalPages := int((total + int64(limit) - 1) / int64(limit))

	return &domain.PagedResponse{
		Data:       courts,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}, nil
}

func (uc *CourtUseCase) ConfigureSchedule(ctx context.Context, courtID primitive.ObjectID, schedule []domain.CourtSchedule, userID string) error {
	court, err := uc.repo.FindByID(ctx, courtID)
	if err != nil {
		return err
	}

	center, err := uc.centerRepo.FindByID(ctx, court.SportCenterID)
	if err != nil {
		return err
	}

	// Verify permissions
	isOwner := false
	for _, u := range center.Users {
		if u == userID {
			isOwner = true
			break
		}
	}
	if !isOwner {
		return fmt.Errorf("user is not authorized to configure schedule for this court")
	}

	court.Schedule = applyPaymentModeToCourtSchedule(center.PaymentMode, schedule)
	court.UpdatedAt = time.Now()
	return uc.repo.Update(ctx, court)
}

func (uc *CourtUseCase) UpdateScheduleSlot(ctx context.Context, courtID primitive.ObjectID, slot domain.CourtSchedule, userID string) error {
	court, err := uc.repo.FindByID(ctx, courtID)
	if err != nil {
		return err
	}

	center, err := uc.centerRepo.FindByID(ctx, court.SportCenterID)
	if err != nil {
		return err
	}

	// Verify permissions
	isOwner := false
	for _, u := range center.Users {
		if u == userID {
			isOwner = true
			break
		}
	}
	if !isOwner {
		return fmt.Errorf("user is not authorized to configure schedule for this court")
	}

	slot = applyPaymentModeToCourtSchedule(center.PaymentMode, []domain.CourtSchedule{slot})[0]

	return uc.repo.UpdateScheduleSlot(ctx, courtID, slot)
}

func (uc *CourtUseCase) GetCourtSchedule(ctx context.Context, courtID primitive.ObjectID, date time.Time, all bool) ([]domain.CourtSchedule, error) {
	court, err := uc.repo.FindByID(ctx, courtID)
	if err != nil {
		return nil, err
	}

	loc := domain.GetSantiagoLocation()
	searchDate := domain.SantiagoCivilDate(date)
	bookings, _ := uc.bookingRepo.FindByCourtAndDate(ctx, courtID, searchDate)
	bookedHours := make(map[int]bool)
	for _, b := range bookings {
		if b.Status == domain.BookingStatusConfirmed {
			key := b.Hour*60 + b.Minutes
			bookedHours[key] = true
		}
	}

	nowInLoc := time.Now().In(loc)
	result := []domain.CourtSchedule{}
	for _, s := range court.Schedule {
		sch := s
		slotKey := s.Hour*60 + s.Minutes
		if bookedHours[slotKey] {
			sch.Status = "booked"
		}

		// Check if slot has already passed
		// Forcing Chile timezone comparison to match the user's local experience
		slotTime := time.Date(date.Year(), date.Month(), date.Day(), s.Hour, s.Minutes, 0, 0, loc)
		if slotTime.Before(nowInLoc) && sch.Status == "available" {
			sch.Status = "passed"
		}

		if all || sch.Status == "available" {
			result = append(result, sch)
		}
	}

	return result, nil
}

func (uc *CourtUseCase) GetSportCenterSchedules(ctx context.Context, centerID primitive.ObjectID, all bool) (map[string][]domain.CourtSchedule, error) {
	courts, err := uc.repo.FindByCenterID(ctx, centerID)
	if err != nil {
		return nil, err
	}

	result := make(map[string][]domain.CourtSchedule)
	for _, court := range courts {
		schedules := court.Schedule
		if !all {
			available := []domain.CourtSchedule{}
			for _, s := range schedules {
				if s.Status == "available" {
					available = append(available, s)
				}
			}
			schedules = available
		}
		result[court.Name] = schedules
	}
	return result, nil
}

type CenterCourtsResponse struct {
	SportCenter domain.SportCenter `json:"sport_center"`
	Courts      []domain.Court     `json:"courts"`
}

func (uc *CourtUseCase) GetCourtsByAdminUser(ctx context.Context, userID string) ([]CenterCourtsResponse, error) {
	// Find centers for this user
	centers, err := uc.centerRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	result := []CenterCourtsResponse{}
	for _, center := range centers {
		courts, err := uc.repo.FindByCenterID(ctx, center.ID)
		if err != nil {
			return nil, err
		}
		if courts == nil {
			courts = []domain.Court{}
		}

		// Asignar false por defecto si no tiene valor el slot
		for i := range courts {
			for j := range courts[i].Schedule {
				if courts[i].Schedule[j].PartialPaymentEnabled == nil {
					defaultValue := false
					courts[i].Schedule[j].PartialPaymentEnabled = &defaultValue
				}
			}
		}

		result = append(result, CenterCourtsResponse{
			SportCenter: center,
			Courts:      courts,
		})
	}
	return result, nil
}

func (uc *CourtUseCase) GetSportCenterSchedulesWithBookings(ctx context.Context, centerID primitive.ObjectID, all bool) ([]CourtScheduleResponse, error) {
	courts, err := uc.repo.FindByCenterID(ctx, centerID)
	if err != nil {
		return nil, err
	}

	result := []CourtScheduleResponse{}
	for _, court := range courts {
		// NOTA: Como CourtUseCase no tiene bookingRepo por defecto y no quiero romper dependencias circulares
		// si fuera necesario, pero aquí usaremos la lógica de marcar como booked.
		schedules := court.Schedule
		enrichedSchedules := []EnrichedCourtSchedule{}
		for _, s := range schedules {
			enrichedSchedules = append(enrichedSchedules, EnrichedCourtSchedule{
				Hour:               s.Hour,
				Minutes:            s.Minutes,
				Price:              s.Price,
				Status:             s.Status,
				PaymentRequired:    s.PaymentRequired,
				PaymentOptional:    s.PaymentOptional,
				IsPartialPayment:   false,
				PartialPaymentPaid: false,
			})
		}

		result = append(result, CourtScheduleResponse{
			ID:       court.ID,
			Name:     court.Name,
			Schedule: enrichedSchedules,
		})
	}
	return result, nil
}

// SetPaymentMode cambia solo la modalidad legacy del centro, con las mismas
// consecuencias que el panel de ajustes (franjas y credenciales de MP).
func (uc *SportCenterUseCase) SetPaymentMode(ctx context.Context, id primitive.ObjectID, mode string) error {
	return uc.UpdateSettings(ctx, id, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, &mode)
}
