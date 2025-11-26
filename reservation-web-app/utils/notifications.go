package utils

import (
	"fmt"
	"net/smtp"
	"sync"
	"time"
)

// NotificationType represents different types of notifications
type NotificationType string

const (
	ReservationConfirmed NotificationType = "reservation_confirmed"
	ReservationCancelled NotificationType = "reservation_cancelled"
	ReservationUpcoming  NotificationType = "reservation_upcoming"
	ReservationReminder  NotificationType = "reservation_reminder"
)

// Notification represents a notification to be sent
type Notification struct {
	ID          string
	Type        NotificationType
	Recipient   string
	Subject     string
	Body        string
	ScheduledAt time.Time
	Sent        bool
	CreatedAt   time.Time
}

// NotificationService manages notifications
type NotificationService struct {
	notifications map[string]*Notification
	mutex         sync.RWMutex
	emailConfig   EmailConfig
}

// EmailConfig holds email configuration
type EmailConfig struct {
	SMTPServer string
	SMTPPort   int
	Username   string
	Password   string
	From       string
}

// NewNotificationService creates a new notification service
func NewNotificationService(emailConfig EmailConfig) *NotificationService {
	ns := &NotificationService{
		notifications: make(map[string]*Notification),
		emailConfig:   emailConfig,
	}
	
	// Start notification processor in background
	go ns.processNotifications()
	
	return ns
}

// ScheduleNotification schedules a notification to be sent at a specific time
func (ns *NotificationService) ScheduleNotification(notificationType NotificationType, recipient, subject, body string, scheduledAt time.Time) string {
	ns.mutex.Lock()
	defer ns.mutex.Unlock()
	
	id := fmt.Sprintf("notif_%d", time.Now().UnixNano())
	notification := &Notification{
		ID:          id,
		Type:        notificationType,
		Recipient:   recipient,
		Subject:     subject,
		Body:        body,
		ScheduledAt: scheduledAt,
		Sent:        false,
		CreatedAt:   time.Now(),
	}
	
	ns.notifications[id] = notification
	InfoWithFields("Notification scheduled", map[string]interface{}{
		"notification_id": id,
		"type":            string(notificationType),
		"recipient":       recipient,
		"scheduled_at":    scheduledAt,
	})
	
	return id
}

// processNotifications processes scheduled notifications
func (ns *NotificationService) processNotifications() {
	ticker := time.NewTicker(30 * time.Second) // Check every 30 seconds
	defer ticker.Stop()
	
	for range ticker.C {
		ns.mutex.Lock()
		var toRemove []string
		
		for id, notification := range ns.notifications {
			if !notification.Sent && time.Now().After(notification.ScheduledAt) {
				// Send the notification
				if err := ns.sendNotification(notification); err != nil {
					ErrorWithFields("Failed to send notification", map[string]interface{}{
						"notification_id": id,
						"error":           err,
					})
				} else {
					notification.Sent = true
					InfoWithFields("Notification sent", map[string]interface{}{
						"notification_id": id,
						"type":            string(notification.Type),
						"recipient":       notification.Recipient,
					})
				}
				
				// Mark for removal if sent or too old
				if notification.Sent || time.Since(notification.ScheduledAt) > 24*time.Hour {
					toRemove = append(toRemove, id)
				}
			}
		}
		
		// Remove processed notifications
		for _, id := range toRemove {
			delete(ns.notifications, id)
		}
		
		ns.mutex.Unlock()
	}
}

// sendNotification sends an individual notification
func (ns *NotificationService) sendNotification(notification *Notification) error {
	if ns.emailConfig.SMTPServer == "" {
		// If no email config, log as info instead
		InfoWithFields("Notification would be sent (no email config)", map[string]interface{}{
			"recipient": notification.Recipient,
			"subject":   notification.Subject,
			"body":      notification.Body,
		})
		return nil
	}
	
	// Create the email message
	message := fmt.Sprintf(
		"To: %s\r\nSubject: %s\r\n\r\n%s",
		notification.Recipient,
		notification.Subject,
		notification.Body,
	)

	// Connect to the SMTP server
	auth := smtp.PlainAuth("", ns.emailConfig.Username, ns.emailConfig.Password, ns.emailConfig.SMTPServer)
	
	err := smtp.SendMail(
		fmt.Sprintf("%s:%d", ns.emailConfig.SMTPServer, ns.emailConfig.SMTPPort),
		auth,
		ns.emailConfig.From,
		[]string{notification.Recipient},
		[]byte(message),
	)
	
	return err
}

// SendImmediateNotification sends a notification immediately
func (ns *NotificationService) SendImmediateNotification(notificationType NotificationType, recipient, subject, body string) error {
	notification := &Notification{
		ID:          fmt.Sprintf("immediate_%d", time.Now().UnixNano()),
		Type:        notificationType,
		Recipient:   recipient,
		Subject:     subject,
		Body:        body,
		ScheduledAt: time.Now(),
		Sent:        false,
		CreatedAt:   time.Now(),
	}
	
	err := ns.sendNotification(notification)
	if err != nil {
		ErrorWithFields("Failed to send immediate notification", map[string]interface{}{
			"recipient": notification.Recipient,
			"error":     err,
		})
	} else {
		InfoWithFields("Immediate notification sent", map[string]interface{}{
			"recipient": notification.Recipient,
			"type":      string(notificationType),
		})
	}
	
	return err
}

// Global notification service instance
var globalNotificationService *NotificationService

// InitializeNotificationService initializes the global notification service
func InitializeNotificationService(emailConfig EmailConfig) {
	globalNotificationService = NewNotificationService(emailConfig)
}

// ScheduleNotification schedules a notification using the global service
func ScheduleNotification(notificationType NotificationType, recipient, subject, body string, scheduledAt time.Time) string {
	if globalNotificationService == nil {
		Error("Notification service not initialized")
		return ""
	}
	return globalNotificationService.ScheduleNotification(notificationType, recipient, subject, body, scheduledAt)
}

// SendImmediateNotification sends an immediate notification using the global service
func SendImmediateNotification(notificationType NotificationType, recipient, subject, body string) error {
	if globalNotificationService == nil {
		Error("Notification service not initialized")
		return fmt.Errorf("notification service not initialized")
	}
	return globalNotificationService.SendImmediateNotification(notificationType, recipient, subject, body)
}

// ReservationScheduler handles scheduling of reservations
type ReservationScheduler struct {
	notificationService *NotificationService
}

// NewReservationScheduler creates a new reservation scheduler
func NewReservationScheduler(notificationService *NotificationService) *ReservationScheduler {
	scheduler := &ReservationScheduler{
		notificationService: notificationService,
	}
	
	// Start monitoring for upcoming reservations
	go scheduler.monitorUpcomingReservations()
	
	return scheduler
}

// ScheduleConfirmation sends confirmation notification
func (rs *ReservationScheduler) ScheduleConfirmation(reservationID uint, customerEmail, customerName, serviceName string, reservationDate time.Time) {
	subject := "Reservation Confirmed"
	body := fmt.Sprintf(
		"Dear %s,\n\nYour reservation for %s on %s has been confirmed.\n\nThank you for choosing our service!\n\nReservation ID: %d",
		customerName,
		serviceName,
		reservationDate.Format("January 2, 2006 at 3:04 PM"),
		reservationID,
	)
	
	// Send immediate confirmation
	SendImmediateNotification(ReservationConfirmed, customerEmail, subject, body)
}

// ScheduleReminder schedules a reminder notification before the reservation
func (rs *ReservationScheduler) ScheduleReminder(reservationID uint, customerEmail, customerName, serviceName string, reservationDate time.Time) {
	// Schedule reminder 24 hours before reservation
	reminderTime := reservationDate.Add(-24 * time.Hour)
	
	subject := "Reservation Reminder"
	body := fmt.Sprintf(
		"Dear %s,\n\nThis is a reminder that your reservation for %s is scheduled for %s.\n\nPlease be on time!\n\nReservation ID: %d",
		customerName,
		serviceName,
		reservationDate.Format("January 2, 2006 at 3:04 PM"),
		reservationID,
	)
	
	ScheduleNotification(ReservationReminder, customerEmail, subject, body, reminderTime)
}

// ScheduleCancellation sends cancellation notification
func (rs *ReservationScheduler) ScheduleCancellation(reservationID uint, customerEmail, customerName, serviceName string, reservationDate time.Time) {
	subject := "Reservation Cancelled"
	body := fmt.Sprintf(
		"Dear %s,\n\nYour reservation for %s on %s has been cancelled.\n\nReservation ID: %d",
		customerName,
		serviceName,
		reservationDate.Format("January 2, 2006 at 3:04 PM"),
		reservationID,
	)
	
	SendImmediateNotification(ReservationCancelled, customerEmail, subject, body)
}

// monitorUpcomingReservations periodically checks for upcoming reservations and sends notifications
func (rs *ReservationScheduler) monitorUpcomingReservations() {
	ticker := time.NewTicker(1 * time.Hour) // Check every hour
	defer ticker.Stop()
	
	for range ticker.C {
		// This would normally query the database for upcoming reservations
		// Since we don't have direct database access in utils, we'll just log
		Info("Checking for upcoming reservations for notifications...")
	}
}