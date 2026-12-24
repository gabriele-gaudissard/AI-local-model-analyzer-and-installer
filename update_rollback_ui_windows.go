package main

func presentRollbackNotice(detail string) {
	message := translateUI("Update failed. Previous version restored.")
	if detail != "" {
		message += "\n" + localizedError(detail) + "\n\n" + translateUI("Technical details") + ":\n" + detail
	}
	dialog(message, 0x30)
}
