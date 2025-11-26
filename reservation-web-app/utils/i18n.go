package utils

import (
	"sync"
)

// Language represents a language code
type Language string

const (
	English Language = "en"
	Arabic  Language = "ar"
	French  Language = "fr"
	// Add more languages as needed
)

// TranslationMap holds translations for a specific language
type TranslationMap map[string]string

// I18nService provides internationalization functionality
type I18nService struct {
	translations map[Language]TranslationMap
	defaultLang  Language
	mutex        sync.RWMutex
}

// NewI18nService creates a new internationalization service
func NewI18nService() *I18nService {
	service := &I18nService{
		translations: make(map[Language]TranslationMap),
		defaultLang:  English,
	}
	
	// Initialize with default translations
	service.initializeDefaultTranslations()
	
	return service
}

// initializeDefaultTranslations sets up default English translations
func (i *I18nService) initializeDefaultTranslations() {
	// English translations
	i.translations[English] = TranslationMap{
		"AppName":                    "Professional Reservation System",
		"Home":                       "Home",
		"Reservations":               "Reservations",
		"NewReservation":             "New Reservation",
		"Login":                      "Login",
		"Logout":                     "Logout",
		"AddNewReservation":          "Add New Reservation",
		"ReservationList":            "Reservation List",
		"Service":                    "Service",
		"Customer":                   "Customer",
		"Date":                       "Date",
		"Time":                       "Time",
		"Guests":                     "Guests",
		"Status":                     "Status",
		"Amount":                     "Amount",
		"Actions":                    "Actions",
		"SearchReservations":         "Search reservations by customer name, email, or service...",
		"AllStatuses":                "All Statuses",
		"Pending":                    "Pending",
		"Confirmed":                  "Confirmed",
		"Cancelled":                  "Cancelled",
		"Completed":                  "Completed",
		"View":                       "View",
		"CustomerInformation":        "Customer Information",
		"CustomerName":               "Customer Name",
		"Email":                      "Email Address",
		"Phone":                      "Phone Number",
		"ReservationDetails":         "Reservation Details",
		"ServiceType":                "Service Type",
		"ServiceName":                "Service Name",
		"ReservationDate":            "Reservation Date",
		"ReservationTime":            "Reservation Time",
		"NumberOfGuests":             "Number of Guests",
		"PaymentInformation":         "Payment Information",
		"TotalAmount":                "Total Amount ($)",
		"PaymentStatus":              "Payment Status",
		"SpecialRequests":            "Special Requests",
		"ReservationStatus":          "Reservation Status",
		"SaveReservation":            "Save Reservation",
		"Cancel":                     "Cancel",
		"Search":                     "Search",
		"Export":                     "Export",
		"ExportAsCSV":                "Export as CSV",
		"ExportAsJSON":               "Export as JSON",
		"PerPage":                    "per page",
		"Results":                    "results",
		"Showing":                    "Showing",
		"Of":                         "of",
		"ResultsInfo":                "results",
		"Previous":                   "Previous",
		"Next":                       "Next",
		"HotelBooking":               "Hotel Booking",
		"Restaurant":                 "Restaurant",
		"Appointment":                "Appointment",
		"Event":                      "Event",
		"Transport":                  "Transport",
		"Other":                      "Other",
		"AllTypes":                   "All Types",
		"From":                       "From",
		"To":                         "To",
		"All":                        "All",
		"PendingStatus":              "Pending",
		"ConfirmedStatus":            "Confirmed",
		"CancelledStatus":            "Cancelled",
		"CompletedStatus":            "Completed",
		"PendingPayment":             "Pending",
		"PaidPayment":                "Paid",
		"RefundedPayment":            "Refunded",
		"RequiredField":              "This field is required",
		"InvalidEmail":               "Invalid email format",
		"InvalidPhone":               "Invalid phone format",
		"InvalidDate":                "Invalid date format",
		"InvalidAmount":              "Amount cannot be negative",
		"InvalidGuests":              "Number of guests must be between 1 and 100",
		"InvalidStatus":              "Invalid status value",
		"InvalidPaymentStatus":       "Invalid payment status value",
		"ValidationFailed":           "Validation failed",
		"CustomerNameRequired":       "Customer name is required",
		"ServiceNameRequired":        "Service name is required",
		"ReservationDateRequired":    "Reservation date is required",
		"ReservationCreated":         "Reservation created successfully!",
		"ReservationUpdated":         "Reservation updated successfully!",
		"ReservationDeleted":         "Reservation deleted successfully!",
		"LoginCredentials":           "Demo credentials: admin / password",
		"LoginTitle":                 "Login",
		"Username":                   "Username",
		"Password":                   "Password",
		"SignIn":                     "Sign In",
		"Dashboard":                  "Dashboard",
		"Settings":                   "Settings",
		"Profile":                    "Profile",
		"Help":                       "Help",
		"About":                      "About",
		"Contact":                    "Contact",
		"Privacy":                    "Privacy Policy",
		"Terms":                      "Terms of Service",
		"Copyright":                  "© 2025",
		"AllRightsReserved":          "All rights reserved.",
		"ViewReservation":            "View Reservation",
		"EditReservation":            "Edit Reservation",
		"DeleteReservation":          "Delete Reservation",
		"ConfirmDelete":              "Are you sure you want to delete this reservation?",
		"Yes":                        "Yes",
		"No":                         "No",
		"Success":                    "Success",
		"Error":                      "Error",
		"Info":                       "Information",
		"Warning":                    "Warning",
		"Close":                      "Close",
		"Okay":                       "OK",
	}
	
	// Arabic translations (simplified for demonstration)
	i.translations[Arabic] = TranslationMap{
		"AppName":                    "نظام الحجوزات الاحترافي",
		"Home":                       "الرئيسية",
		"Reservations":               "الحجوزات",
		"NewReservation":             "حجز جديد",
		"Login":                      "تسجيل الدخول",
		"Logout":                     "تسجيل الخروج",
		"AddNewReservation":          "إضافة حجز جديد",
		"ReservationList":            "قائمة الحجوزات",
		"Service":                    "الخدمة",
		"Customer":                   "العميل",
		"Date":                       "التاريخ",
		"Time":                       "الوقت",
		"Guests":                     "الضيوف",
		"Status":                     "الحالة",
		"Amount":                     "المبلغ",
		"Actions":                    "الإجراءات",
		"SearchReservations":         "البحث عن الحجوزات حسب اسم العميل أو البريد الإلكتروني أو الخدمة...",
		"AllStatuses":                "جميع الحالات",
		"Pending":                    "معلق",
		"Confirmed":                  "مؤكد",
		"Cancelled":                  "ملغي",
		"Completed":                  "مكتمل",
		"View":                       "عرض",
		"CustomerInformation":        "معلومات العميل",
		"CustomerName":               "اسم العميل",
		"Email":                      "البريد الإلكتروني",
		"Phone":                      "رقم الهاتف",
		"ReservationDetails":         "تفاصيل الحجز",
		"ServiceType":                "نوع الخدمة",
		"ServiceName":                "اسم الخدمة",
		"ReservationDate":            "تاريخ الحجز",
		"ReservationTime":            "وقت الحجز",
		"NumberOfGuests":             "عدد الضيوف",
		"PaymentInformation":         "معلومات الدفع",
		"TotalAmount":                "المبلغ الإجمالي ($)",
		"PaymentStatus":              "حالة الدفع",
		"SpecialRequests":            "طلبات خاصة",
		"ReservationStatus":          "حالة الحجز",
		"SaveReservation":            "حفظ الحجز",
		"Cancel":                     "إلغاء",
		"Search":                     "بحث",
		"Export":                     "تصدير",
		"ExportAsCSV":                "تصدير كـ CSV",
		"ExportAsJSON":               "تصدير كـ JSON",
		"PerPage":                    "لكل صفحة",
		"Results":                    "نتائج",
		"Showing":                    "عرض",
		"Of":                         "من",
		"ResultsInfo":                "النتائج",
		"Previous":                   "السابق",
		"Next":                       "التالي",
		"HotelBooking":               "حجز فندقي",
		"Restaurant":                 "مطعم",
		"Appointment":                "موعد",
		"Event":                      "حدث",
		"Transport":                  "نقل",
		"Other":                      "أخرى",
		"AllTypes":                   "جميع الأنواع",
		"From":                       "من",
		"To":                         "إلى",
		"All":                        "الكل",
		"PendingStatus":              "معلق",
		"ConfirmedStatus":            "مؤكد",
		"CancelledStatus":            "ملغي",
		"CompletedStatus":            "مكتمل",
		"PendingPayment":             "معلق",
		"PaidPayment":                "مدفوع",
		"RefundedPayment":            "مسترجع",
		"RequiredField":              "هذا الحقل مطلوب",
		"InvalidEmail":               "تنسيق بريد إلكتروني غير صحيح",
		"InvalidPhone":               "تنسيق هاتف غير صحيح",
		"InvalidDate":                "تنسيق تاريخ غير صحيح",
		"InvalidAmount":              "لا يمكن أن يكون المبلغ سالبًا",
		"InvalidGuests":              "يجب أن يكون عدد الضيوف بين 1 و 100",
		"InvalidStatus":              "قيمة الحالة غير صحيحة",
		"InvalidPaymentStatus":       "حالة الدفع غير صحيحة",
		"ValidationFailed":           "فشل التحقق من الصحة",
		"CustomerNameRequired":       "اسم العميل مطلوب",
		"ServiceNameRequired":        "اسم الخدمة مطلوب",
		"ReservationDateRequired":    "تاريخ الحجز مطلوب",
		"ReservationCreated":         "تم إنشاء الحجز بنجاح!",
		"ReservationUpdated":         "تم تحديث الحجز بنجاح!",
		"ReservationDeleted":         "تم حذف الحجز بنجاح!",
		"LoginCredentials":           "بيانات الاعتماد التوضيحية: admin / password",
		"LoginTitle":                 "تسجيل الدخول",
		"Username":                   "اسم المستخدم",
		"Password":                   "كلمة المرور",
		"SignIn":                     "تسجيل الدخول",
		"Dashboard":                  "لوحة التحكم",
		"Settings":                   "الإعدادات",
		"Profile":                    "الملف الشخصي",
		"Help":                       "المساعدة",
		"About":                      "حول",
		"Contact":                    "اتصل بنا",
		"Privacy":                    "سياسة الخصوصية",
		"Terms":                      "شروط الاستخدام",
		"Copyright":                  "© 2025",
		"AllRightsReserved":          "جميع الحقوق محفوظة.",
		"ViewReservation":            "عرض الحجز",
		"EditReservation":            "تعديل الحجز",
		"DeleteReservation":          "حذف الحجز",
		"ConfirmDelete":              "هل أنت متأكد أنك تريد حذف هذا الحجز؟",
		"Yes":                        "نعم",
		"No":                         "لا",
		"Success":                    "نجاح",
		"Error":                      "خطأ",
		"Info":                       "معلومة",
		"Warning":                    "تحذير",
		"Close":                      "إغلاق",
		"Okay":                       "حسناً",
	}
	
	// French translations (simplified for demonstration)
	i.translations[French] = TranslationMap{
		"AppName":                    "Système de Réservation Professionnel",
		"Home":                       "Accueil",
		"Reservations":               "Réservations",
		"NewReservation":             "Nouvelle Réservation",
		"Login":                      "Connexion",
		"Logout":                     "Déconnexion",
		"AddNewReservation":          "Ajouter une Nouvelle Réservation",
		"ReservationList":            "Liste des Réservations",
		"Service":                    "Service",
		"Customer":                   "Client",
		"Date":                       "Date",
		"Time":                       "Heure",
		"Guests":                     "Invités",
		"Status":                     "Statut",
		"Amount":                     "Montant",
		"Actions":                    "Actions",
		"SearchReservations":         "Rechercher des réservations par nom de client, e-mail ou service...",
		"AllStatuses":                "Tous les statuts",
		"Pending":                    "En attente",
		"Confirmed":                  "Confirmé",
		"Cancelled":                  "Annulé",
		"Completed":                  "Terminé",
		"View":                       "Voir",
		"CustomerInformation":        "Informations Client",
		"CustomerName":               "Nom du Client",
		"Email":                      "Adresse E-mail",
		"Phone":                      "Numéro de Téléphone",
		"ReservationDetails":         "Détails de la Réservation",
		"ServiceType":                "Type de Service",
		"ServiceName":                "Nom du Service",
		"ReservationDate":            "Date de Réservation",
		"ReservationTime":            "Heure de Réservation",
		"NumberOfGuests":             "Nombre d'Invités",
		"PaymentInformation":         "Informations de Paiement",
		"TotalAmount":                "Montant Total ($)",
		"PaymentStatus":              "Statut de Paiement",
		"SpecialRequests":            "Demandes Spéciales",
		"ReservationStatus":          "Statut de la Réservation",
		"SaveReservation":            "Enregistrer la Réservation",
		"Cancel":                     "Annuler",
		"Search":                     "Rechercher",
		"Export":                     "Exporter",
		"ExportAsCSV":                "Exporter en CSV",
		"ExportAsJSON":               "Exporter en JSON",
		"PerPage":                    "par page",
		"Results":                    "résultats",
		"Showing":                    "Affichage de",
		"Of":                         "sur",
		"ResultsInfo":                "résultats",
		"Previous":                   "Précédent",
		"Next":                       "Suivant",
		"HotelBooking":               "Réservation Hôtelière",
		"Restaurant":                 "Restaurant",
		"Appointment":                "Rendez-vous",
		"Event":                      "Événement",
		"Transport":                  "Transport",
		"Other":                      "Autre",
		"AllTypes":                   "Tous les types",
		"From":                       "Du",
		"To":                         "Au",
		"All":                        "Tous",
		"PendingStatus":              "En attente",
		"ConfirmedStatus":            "Confirmé",
		"CancelledStatus":            "Annulé",
		"CompletedStatus":            "Terminé",
		"PendingPayment":             "En attente",
		"PaidPayment":                "Payé",
		"RefundedPayment":            "Remboursé",
		"RequiredField":              "Ce champ est requis",
		"InvalidEmail":               "Format d'e-mail invalide",
		"InvalidPhone":               "Format de téléphone invalide",
		"InvalidDate":                "Format de date invalide",
		"InvalidAmount":              "Le montant ne peut pas être négatif",
		"InvalidGuests":              "Le nombre d'invités doit être entre 1 et 100",
		"InvalidStatus":              "Valeur de statut invalide",
		"InvalidPaymentStatus":       "Statut de paiement invalide",
		"ValidationFailed":           "Échec de la validation",
		"CustomerNameRequired":       "Le nom du client est requis",
		"ServiceNameRequired":        "Le nom du service est requis",
		"ReservationDateRequired":    "La date de réservation est requise",
		"ReservationCreated":         "Réservation créée avec succès !",
		"ReservationUpdated":         "Réservation mise à jour avec succès !",
		"ReservationDeleted":         "Réservation supprimée avec succès !",
		"LoginCredentials":           "Identifiants de démonstration : admin / password",
		"LoginTitle":                 "Connexion",
		"Username":                   "Nom d'utilisateur",
		"Password":                   "Mot de passe",
		"SignIn":                     "Se connecter",
		"Dashboard":                  "Tableau de bord",
		"Settings":                   "Paramètres",
		"Profile":                    "Profil",
		"Help":                       "Aide",
		"About":                      "À propos",
		"Contact":                    "Contact",
		"Privacy":                    "Politique de confidentialité",
		"Terms":                      "Conditions d'utilisation",
		"Copyright":                  "© 2025",
		"AllRightsReserved":          "Tous droits réservés.",
		"ViewReservation":            "Voir la réservation",
		"EditReservation":            "Modifier la réservation",
		"DeleteReservation":          "Supprimer la réservation",
		"ConfirmDelete":              "Êtes-vous sûr de vouloir supprimer cette réservation ?",
		"Yes":                        "Oui",
		"No":                         "Non",
		"Success":                    "Succès",
		"Error":                      "Erreur",
		"Info":                       "Information",
		"Warning":                    "Avertissement",
		"Close":                      "Fermer",
		"Okay":                       "OK",
	}
}

// T translates a key for a given language
func (i *I18nService) T(lang Language, key string) string {
	i.mutex.RLock()
	defer i.mutex.RUnlock()
	
	// First try to get translation for the requested language
	if translations, exists := i.translations[lang]; exists {
		if translation, exists := translations[key]; exists {
			return translation
		}
	}
	
	// If not found, try the default language
	if translations, exists := i.translations[i.defaultLang]; exists {
		if translation, exists := translations[key]; exists {
			return translation
		}
	}
	
	// If still not found, return the key itself
	return key
}

// AddTranslation adds or updates a translation for a specific language
func (i *I18nService) AddTranslation(lang Language, key, translation string) {
	i.mutex.Lock()
	defer i.mutex.Unlock()
	
	if _, exists := i.translations[lang]; !exists {
		i.translations[lang] = make(TranslationMap)
	}
	
	i.translations[lang][key] = translation
}

// AddTranslations adds multiple translations for a specific language
func (i *I18nService) AddTranslations(lang Language, translations TranslationMap) {
	i.mutex.Lock()
	defer i.mutex.Unlock()
	
	if _, exists := i.translations[lang]; !exists {
		i.translations[lang] = make(TranslationMap)
	}
	
	for key, translation := range translations {
		i.translations[lang][key] = translation
	}
}

// DetectLanguage detects the user's preferred language from headers
func (i *I18nService) DetectLanguage(userLang string) Language {
	// For now, return the user language if supported, otherwise default to English
	switch Language(userLang) {
	case English, Arabic, French:
		return Language(userLang)
	default:
		return i.defaultLang
	}
}

// Global i18n service instance
var globalI18nService = NewI18nService()

// T translates using the global service
func T(lang Language, key string) string {
	return globalI18nService.T(lang, key)
}

// AddTranslation adds a translation using the global service
func AddTranslation(lang Language, key, translation string) {
	globalI18nService.AddTranslation(lang, key, translation)
}

// AddTranslations adds multiple translations using the global service
func AddTranslations(lang Language, translations TranslationMap) {
	globalI18nService.AddTranslations(lang, translations)
}

// DetectLanguage detects language using the global service
func DetectLanguage(userLang string) Language {
	return globalI18nService.DetectLanguage(userLang)
}