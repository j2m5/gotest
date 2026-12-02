package handlers

import (
	"errors"
	"log/slog"
	"net/http"

	"gotest/internal/ability"
	"gotest/internal/auth"
	"gotest/internal/character"
	"gotest/internal/combat"
	"gotest/internal/crafting"
	"gotest/internal/equipment"
	"gotest/internal/forum"
	"gotest/internal/httpapi"
	"gotest/internal/inventory"
	"gotest/internal/merchant"
	"gotest/internal/npc"
	"gotest/internal/observability"
	"gotest/internal/outpost"
	"gotest/internal/presence"
	"gotest/internal/social"
	"gotest/internal/validation"
	"gotest/internal/wallet"
	"gotest/internal/world"
)

// Domain errors are translated at the HTTP boundary. Modules do not depend on
// transport codes, and wrapped errors keep their original meaning.
func respondError(w http.ResponseWriter, r *http.Request, err error) {
	var invalid *validation.Error
	var banned *auth.AccountBannedError
	switch {
	case errors.Is(err, crafting.ErrInvalid):
		httpapi.WriteError(w, 400, httpapi.CodeInvalidRequest, "Проверьте параметры ремесла", nil)
	case errors.Is(err, crafting.ErrBusy):
		httpapi.WriteError(w, 409, "crafting_busy", "Персонаж занят ремеслом. Дождитесь окончания работы", nil)
	case errors.Is(err, crafting.ErrSlots):
		httpapi.WriteError(w, 409, "crafting_slots_full", "Слоты для профессий этого типа уже заняты", nil)
	case errors.Is(err, crafting.ErrMaterials):
		httpapi.WriteError(w, 409, "crafting_materials", "Для изготовления не хватает материалов", nil)
	case errors.Is(err, crafting.ErrChanged):
		httpapi.WriteError(w, 409, "crafting_changed", "Условия ремесла изменились. Обновите страницу", nil)
	case errors.Is(err, crafting.ErrUnavailable):
		httpapi.WriteError(w, 409, "crafting_unavailable", "Профессия, миссия или рецепт недоступны для этого действия", nil)
	case errors.Is(err, outpost.ErrInvalidInput):
		httpapi.WriteError(w, 400, httpapi.CodeInvalidRequest, "Проверьте параметры штурма форпоста", nil)
	case errors.Is(err, outpost.ErrUnavailable):
		httpapi.WriteError(w, 409, "outpost_unavailable", "Штурм форпоста изменился или недоступен. Обновите данные", nil)
	case errors.Is(err, outpost.ErrCooldown):
		httpapi.WriteError(w, 409, "outpost_cooldown", "Дождитесь восстановления перед следующим ударом", nil)
	case errors.Is(err, equipment.ErrInvalidInput):
		httpapi.WriteError(w, 400, httpapi.CodeInvalidRequest, "Проверьте параметры экипировки", nil)
	case errors.Is(err, equipment.ErrItemNotFound):
		httpapi.WriteError(w, 404, "item_not_found", "Предмет не найден в инвентаре персонажа", nil)
	case errors.Is(err, equipment.ErrChanged):
		httpapi.WriteError(w, 409, "equipment_changed", "Экипировка уже изменилась. Обновите её перед следующим действием", nil)
	case errors.Is(err, equipment.ErrIncompatible):
		httpapi.WriteError(w, 409, "equipment_incompatible", "Вещь не подходит этому персонажу или слоту либо уже надета", nil)
	case errors.Is(err, equipment.ErrLevelRequired):
		httpapi.WriteError(w, 409, "equipment_level_required", "Персонаж ещё не достиг требуемого уровня вещи", nil)
	case errors.Is(err, equipment.ErrOverflow):
		httpapi.WriteError(w, 409, "equipment_overflow", "Превышен допустимый предел характеристик", nil)
	case errors.Is(err, merchant.ErrInvalidInput), errors.Is(err, inventory.ErrInvalidInput):
		httpapi.WriteError(w, 400, httpapi.CodeInvalidRequest, "Проверьте параметры покупки, продажи или инвентаря", nil)
	case errors.Is(err, merchant.ErrUnavailable):
		httpapi.WriteError(w, 404, "merchant_unavailable", "Торговец сейчас недоступен", nil)
	case errors.Is(err, merchant.ErrOfferUnavailable):
		httpapi.WriteError(w, 404, "offer_unavailable", "Эта вещь недоступна для покупки", nil)
	case errors.Is(err, merchant.ErrItemUnavailable):
		httpapi.WriteError(w, 404, "sale_item_unavailable", "Предмет недоступен для продажи", nil)
	case errors.Is(err, merchant.ErrItemEquipped):
		httpapi.WriteError(w, 409, "sale_item_equipped", "Сначала снимите предмет", nil)
	case errors.Is(err, merchant.ErrSaleConflict):
		httpapi.WriteError(w, 409, "sale_conflict", "Этот запрос уже использован для другой продажи", nil)
	case errors.Is(err, merchant.ErrPriceChanged):
		httpapi.WriteError(w, 409, "price_changed", "Цена изменилась. Обновите список товаров", nil)
	case errors.Is(err, merchant.ErrConflict):
		httpapi.WriteError(w, 409, "purchase_conflict", "Этот запрос уже использован для другой покупки", nil)
	case errors.Is(err, wallet.ErrInsufficientFunds):
		httpapi.WriteError(w, 409, "insufficient_funds", "Недостаточно кредитов", nil)
	case errors.Is(err, combat.ErrInvalidInput):
		httpapi.WriteError(w, 400, httpapi.CodeInvalidRequest, "Укажите корректные параметры боя", nil)
	case errors.Is(err, combat.ErrInBattle):
		httpapi.WriteError(w, 409, "character_in_battle", "Сначала завершите бой или отступите", nil)
	case errors.Is(err, combat.ErrNPCUnavailable):
		httpapi.WriteError(w, 409, "npc_unavailable", "Противник сейчас недоступен", nil)
	case errors.Is(err, combat.ErrConflict):
		httpapi.WriteError(w, 409, "combat_conflict", "Этот запрос уже использован для другого действия", nil)
	case errors.Is(err, combat.ErrNotFound):
		httpapi.WriteError(w, 404, "battle_not_found", "Бой не найден", nil)
	case errors.Is(err, combat.ErrFinished):
		httpapi.WriteError(w, 409, "battle_finished", "Бой уже завершён", nil)
	case errors.Is(err, combat.ErrDefeated), errors.Is(err, ability.ErrDefeated):
		httpapi.WriteError(w, 409, "character_defeated", "Дождитесь восстановления здоровья", nil)
	case errors.Is(err, ability.ErrUnavailable):
		httpapi.WriteError(w, 409, "ability_unavailable", "Умение недоступно этому персонажу", nil)
	case errors.Is(err, ability.ErrCooldown):
		httpapi.WriteError(w, 409, "ability_cooldown", "Умение ещё восстанавливается", nil)
	case errors.Is(err, ability.ErrGlobalCooldown):
		httpapi.WriteError(w, 409, "global_cooldown", "Дождитесь окончания общего кулдауна", nil)
	case errors.Is(err, character.ErrInsufficientEnergy):
		httpapi.WriteError(w, 409, "insufficient_energy", "Недостаточно энергии", nil)
	case errors.Is(err, ability.ErrInvalidInput):
		httpapi.WriteError(w, 400, httpapi.CodeInvalidRequest, "Укажите корректные параметры персонажа", nil)
	case errors.Is(err, wallet.ErrInvalidInput):
		httpapi.WriteError(w, 400, httpapi.CodeInvalidRequest, "Укажите корректные параметры кошелька", nil)
	case errors.Is(err, world.ErrInvalidInput):
		httpapi.WriteError(w, 400, httpapi.CodeInvalidRequest, "Укажите корректные параметры перемещения", nil)
	case errors.Is(err, npc.ErrInvalidInput):
		httpapi.WriteError(w, 400, httpapi.CodeInvalidRequest, "Укажите корректные параметры персонажа и локации", nil)
	case errors.Is(err, character.ErrSelectionRequired):
		httpapi.WriteError(w, 409, "character_required", "Сначала выберите персонажа", nil)
	case errors.Is(err, character.ErrSelectionChanged):
		httpapi.WriteError(w, 409, "character_changed", "Активный персонаж изменился. Обновите данные", nil)
	case errors.Is(err, world.ErrPositionChanged):
		httpapi.WriteError(w, 409, "position_changed", "Персонаж уже переместился. Обновите местоположение", nil)
	case errors.Is(err, world.ErrWrongPlanet):
		httpapi.WriteError(w, 409, "planet_changed", "Локации не относятся к текущей планете. Откройте их заново с экрана галактики", nil)
	case errors.Is(err, world.ErrLocationNotFound):
		httpapi.WriteError(w, 404, "location_not_found", "Локация не найдена", nil)
	case errors.Is(err, world.ErrAccessDenied):
		httpapi.WriteError(w, 403, "world_access_denied", "Планета недоступна для вашей фракции", nil)
	case errors.Is(err, world.ErrNotFound):
		httpapi.WriteError(w, 404, "planet_not_found", "Планета не найдена", nil)
	case errors.Is(err, world.ErrLocationsUnavailable):
		httpapi.WriteError(w, 409, "locations_unavailable", "На планете нет доступных локаций", nil)
	case errors.Is(err, presence.ErrInvalidInput):
		httpapi.WriteError(w, 400, httpapi.CodeInvalidRequest, "Укажите корректные параметры персонажа", nil)
	case errors.Is(err, presence.ErrCharacterChanged):
		httpapi.WriteError(w, 409, "character_changed", "Активный персонаж изменился. Обновите данные", nil)
	case errors.As(err, &invalid):
		httpapi.WriteError(w, 422, httpapi.CodeValidationFailed, "Проверьте заполненные поля", invalid.Fields)
	case errors.Is(err, auth.ErrUnauthenticated), errors.Is(err, character.ErrUnauthenticated):
		httpapi.WriteError(w, 401, httpapi.CodeUnauthenticated, "Необходимо войти в аккаунт", nil)
	case errors.Is(err, auth.ErrInvalidCredentials):
		httpapi.WriteError(w, 401, "invalid_credentials", "Неверный email или пароль", nil)
	case errors.As(err, &banned):
		until := "бессрочно"
		if banned.ExpiresAt != nil {
			until = "до " + banned.ExpiresAt.UTC().Format("02.01.2006 15:04 MST")
		}
		httpapi.WriteError(w, 403, "account_banned", "Аккаунт заблокирован "+until+". Причина: "+banned.Reason, nil)
	case errors.Is(err, forum.ErrNotFound):
		httpapi.WriteError(w, 404, "forum_not_found", "Тема или сообщение не найдены", nil)
	case errors.Is(err, forum.ErrBanned):
		httpapi.WriteError(w, 403, "forum_banned", "Публикации на форуме временно заблокированы", nil)
	case errors.Is(err, forum.ErrClosed):
		httpapi.WriteError(w, 409, "forum_closed", "Тема закрыта для новых публикаций и изменений", nil)
	case errors.Is(err, forum.ErrConflict):
		httpapi.WriteError(w, 409, "forum_conflict", "Запись уже изменилась. Обновите её перед повторным редактированием", nil)
	case errors.Is(err, forum.ErrTooFast):
		w.Header().Set("Retry-After", "5")
		httpapi.WriteError(w, 429, "rate_limited", "Подождите пять секунд перед следующей публикацией", nil)
	case errors.Is(err, social.ErrForbidden):
		httpapi.WriteError(w, 403, "forbidden", "Недостаточно прав для этого действия", nil)
	case errors.Is(err, social.ErrNotFound):
		httpapi.WriteError(w, 404, "social_not_found", "Запись не найдена", nil)
	case errors.Is(err, social.ErrChatBanned):
		httpapi.WriteError(w, 403, "chat_banned", "Отправка сообщений временно заблокирована", nil)
	case errors.Is(err, social.ErrNoCharacter):
		httpapi.WriteError(w, 409, "character_required", "Сначала выберите персонажа", nil)
	case errors.Is(err, social.ErrCharacterChanged):
		httpapi.WriteError(w, 409, "character_changed", "Активный персонаж изменился. Обновите данные", nil)
	case errors.Is(err, social.ErrBanActive):
		httpapi.WriteError(w, 409, "ban_active", "В этом разделе уже действует бан. Сначала снимите его", nil)
	case errors.Is(err, social.ErrTooFast):
		w.Header().Set("Retry-After", "2")
		httpapi.WriteError(w, 429, "rate_limited", "Подождите две секунды перед следующим сообщением", nil)
	case errors.Is(err, auth.ErrUnverified):
		httpapi.WriteError(w, 403, "email_unverified", "Подтвердите email перед входом", nil)
	case errors.Is(err, auth.ErrConflict):
		httpapi.WriteError(w, 409, "account_conflict", "Email или логин уже используется", nil)
	case errors.Is(err, auth.ErrAlreadyVerified):
		httpapi.WriteError(w, 409, "email_already_verified", "Email уже подтверждён", nil)
	case errors.Is(err, auth.ErrInvalidToken):
		httpapi.WriteError(w, 400, "verification_token_invalid", "Ссылка подтверждения недействительна или истекла", nil)
	case errors.Is(err, character.ErrNotFound):
		httpapi.WriteError(w, 404, "character_not_found", "Персонаж не найден", nil)
	case errors.Is(err, character.ErrNameTaken):
		message := "Это имя персонажа уже занято"
		httpapi.WriteError(w, 409, "character_name_taken", message, validation.Fields{"name": {message}})
	case errors.Is(err, character.ErrInvalidClass):
		message := "Выбранный класс недоступен для этой фракции"
		httpapi.WriteError(w, 422, "character_class_mismatch", message, validation.Fields{"class_id": {message}})
	default:
		observability.Logger(r.Context()).LogAttrs(r.Context(), slog.LevelError, "request_failed", observability.ErrorAttrs(err)...)
		httpapi.WriteError(w, 500, httpapi.CodeInternalError, "Внутренняя ошибка сервера", nil)
	}
}
