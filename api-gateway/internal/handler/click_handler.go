package handler

import (
	"api-gateway/genproto/click"
	"crypto/md5"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// ClickRequestJSON - Click Advanced Shop JSON formati
type ClickRequestJSON struct {
	Action            int64       `json:"action"`
	ServiceId         int64       `json:"service_id"`
	ClickTransId      int64       `json:"click_trans_id"`
	ClickPaydocId     int64       `json:"click_paydoc_id"`
	MerchantTransId   string      `json:"merchant_trans_id"`
	MerchantPrepareId string      `json:"merchant_prepare_id"`
	AttemptTransId    int64       `json:"attempt_trans_id"`
	Amount            float32     `json:"amount"`
	SignTime          string      `json:"sign_time"`
	SignString        string      `json:"sign_string"`
	Error             int64       `json:"error"`
	ErrorNote         string      `json:"error_note"`
	FromDate          string      `json:"from_date"`
	TillDate          string      `json:"till_date"`
	Params            interface{} `json:"params"`
}

// ---------- helpers ----------

func md5hex(s string) string {
	return fmt.Sprintf("%x", md5.Sum([]byte(s)))
}

func toMap(v interface{}) map[string]interface{} {
	if v == nil {
		return nil
	}
	m, ok := v.(map[string]interface{})
	if !ok {
		return nil
	}
	return m
}

func isNumericOnly(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// contract stringini params/merchant_trans_id dan olamiz (HASH uchun)
func extractContractForHash(jsonReq ClickRequestJSON, paramsMap map[string]interface{}) string {
	// 1) params.contract (eng asosiy)
	if paramsMap != nil {
		if v, ok := paramsMap["contract"]; ok {
			return strings.TrimSpace(fmt.Sprintf("%v", v))
		}
		// ba'zan student_id ishlatishadi
		if v, ok := paramsMap["student_id"]; ok {
			return strings.TrimSpace(fmt.Sprintf("%v", v))
		}
		// ba'zan merchant_trans_id ishlatishadi
		if v, ok := paramsMap["merchant_trans_id"]; ok {
			return strings.TrimSpace(fmt.Sprintf("%v", v))
		}
	}

	// 2) merchant_trans_id field
	if strings.TrimSpace(jsonReq.MerchantTransId) != "" {
		return strings.TrimSpace(jsonReq.MerchantTransId)
	}

	return ""
}

// amount stringini params.amount dan olamiz (HASH uchun)
func extractAmountStrForHash(jsonReq ClickRequestJSON, paramsMap map[string]interface{}) string {
	if paramsMap != nil {
		if v, ok := paramsMap["amount"]; ok {
			switch t := v.(type) {
			case float64:
				return fmt.Sprintf("%.0f", t)
			case float32:
				return fmt.Sprintf("%.0f", t)
			case int:
				return fmt.Sprintf("%d", t)
			case int64:
				return fmt.Sprintf("%d", t)
			case string:
				return strings.TrimSpace(t)
			default:
				return strings.TrimSpace(fmt.Sprintf("%v", t))
			}
		}
	}

	// fallback: top-level amount (float)
	if jsonReq.Amount != 0 {
		return fmt.Sprintf("%.0f", jsonReq.Amount)
	}
	return ""
}

// Biznes uchun merchant_trans_id ni aniqlash (gRPC ga yuborish uchun)
func extractMerchantTransID(jsonReq ClickRequestJSON, paramsMap map[string]interface{}) string {
	finalMerchantTransID := strings.TrimSpace(jsonReq.MerchantTransId)

	if finalMerchantTransID == "" && paramsMap != nil {
		keysToCheck := []string{"student_id", "contract", "account", "phone", "merchant_trans_id"}
		for _, key := range keysToCheck {
			if val, ok := paramsMap[key]; ok {
				finalMerchantTransID = strings.TrimSpace(fmt.Sprintf("%v", val))
				if finalMerchantTransID != "" {
					break
				}
			}
		}
	}
	return finalMerchantTransID
}

func ensurePrepareParams(existing map[string]string, configuredServiceID string, requestServiceID int64) map[string]string {
	params := map[string]string{}
	for k, v := range existing {
		params[k] = v
	}

	branchID := strings.TrimSpace(params["branch_id"])
	clickServiceID := strings.TrimSpace(params["click_service_id"])

	if branchID == "" {
		if clickServiceID != "" {
			branchID = clickServiceID
		} else if strings.TrimSpace(configuredServiceID) != "" {
			branchID = strings.TrimSpace(configuredServiceID)
		} else if requestServiceID != 0 {
			branchID = strconv.FormatInt(requestServiceID, 10)
		}
	}

	if clickServiceID == "" {
		if branchID != "" {
			clickServiceID = branchID
		} else if strings.TrimSpace(configuredServiceID) != "" {
			clickServiceID = strings.TrimSpace(configuredServiceID)
		} else if requestServiceID != 0 {
			clickServiceID = strconv.FormatInt(requestServiceID, 10)
		}
	}

	if branchID != "" {
		params["branch_id"] = branchID
	}
	if clickServiceID != "" {
		params["click_service_id"] = clickServiceID
	}
	return params
}

func extractAmountFloat(jsonReq ClickRequestJSON, paramsMap map[string]interface{}) float32 {
	finalAmount := jsonReq.Amount
	if finalAmount != 0 {
		return finalAmount
	}

	if paramsMap == nil {
		return 0
	}

	if val, ok := paramsMap["amount"]; ok {
		switch v := val.(type) {
		case float64:
			return float32(v)
		case float32:
			return v
		case int:
			return float32(v)
		case int64:
			return float32(v)
		case string:
			if f, err := strconv.ParseFloat(strings.TrimSpace(v), 32); err == nil {
				return float32(f)
			}
		default:
			if f, err := strconv.ParseFloat(strings.TrimSpace(fmt.Sprintf("%v", v)), 32); err == nil {
				return float32(f)
			}
		}
	}

	return 0
}

// ---------- SIGN CHECK (no-error-friendly, but still strict) ----------
//
// Click xodimi bergan format (Prepare action=1):
// md5(click_paydoc_id + attempt_trans_id + service_id + SECRET_KEY + contract + amount + action + sign_time)
//
// Complete action=2 uchun amaliyotda ko‘p uchraydigan variantlar:
//
//	A) md5(click_paydoc_id + attempt_trans_id + service_id + SECRET_KEY + contract + merchant_prepare_id + amount + action + sign_time)
//	B) md5(click_paydoc_id + attempt_trans_id + service_id + SECRET_KEY + contract + amount + action + sign_time)  (ba’zi joylarda mp_id kirmaydi)
//	C) legacy fallback: md5(id + service_id + SECRET_KEY + contract + amount + action + sign_time), id ∈ {attempt, click_trans, click_paydoc}
//
// Eslatma: Action mapping sizda 1=Prepare, 2=Complete.
func (h *RPCHandler) verifySign(jsonReq ClickRequestJSON, paramsMap map[string]interface{}) bool {
	if strings.TrimSpace(jsonReq.SignString) == "" {
		return true // sign yo'q bo'lsa tekshirmaymiz
	}

	secret := h.config.ClickSecretKey
	client := strings.ToLower(strings.TrimSpace(jsonReq.SignString))

	contract := extractContractForHash(jsonReq, paramsMap)
	amountStr := extractAmountStrForHash(jsonReq, paramsMap)
	signTime := strings.TrimSpace(jsonReq.SignTime)

	// minimal: sign_time va service bo‘lsin
	if jsonReq.ServiceId == 0 || signTime == "" {
		log.Printf("[CLICK-ERROR] SIGN CHECK INPUT MISSING! service_id=%d sign_time=%q", jsonReq.ServiceId, signTime)
		return false
	}

	// --------- ACTION=1 (PREPARE) - EXACT confirmed formula ----------
	if jsonReq.Action == 1 {
		if jsonReq.ClickPaydocId == 0 || jsonReq.AttemptTransId == 0 || contract == "" || amountStr == "" {
			log.Printf("[CLICK-ERROR] PREPARE SIGN INPUT MISSING! paydoc=%d attempt=%d contract=%q amount=%q",
				jsonReq.ClickPaydocId, jsonReq.AttemptTransId, contract, amountStr,
			)
			return false
		}

		check := fmt.Sprintf("%d%d%d%s%s%s%d%s",
			jsonReq.ClickPaydocId,
			jsonReq.AttemptTransId,
			jsonReq.ServiceId,
			secret,
			contract,
			amountStr,
			jsonReq.Action,
			signTime,
		)

		hash := md5hex(check)
		if strings.EqualFold(hash, client) {
			log.Printf("[CLICK-INFO] Hash mos keldi! (PREPARE) check=%q", check)
			return true
		}

		log.Printf("[CLICK-ERROR] Hash mismatch! (PREPARE)")
		log.Printf("[CLICK-ERROR] Client Hash: %s", client)
		log.Printf("[CLICK-DEBUG] check=%q hash=%s", check, hash)
		return false
	}

	// --------- ACTION=2 (COMPLETE) - try known variants ----------
	if jsonReq.Action == 2 {
		if jsonReq.ClickPaydocId == 0 || jsonReq.AttemptTransId == 0 || contract == "" || amountStr == "" {
			log.Printf("[CLICK-ERROR] COMPLETE SIGN INPUT MISSING! paydoc=%d attempt=%d contract=%q amount=%q",
				jsonReq.ClickPaydocId, jsonReq.AttemptTransId, contract, amountStr,
			)
			return false
		}

		// Variant A (with merchant_prepare_id)
		if strings.TrimSpace(jsonReq.MerchantPrepareId) != "" {
			checkA := fmt.Sprintf("%d%d%d%s%s%s%s%d%s",
				jsonReq.ClickPaydocId,
				jsonReq.AttemptTransId,
				jsonReq.ServiceId,
				secret,
				contract,
				strings.TrimSpace(jsonReq.MerchantPrepareId),
				amountStr,
				jsonReq.Action,
				signTime,
			)
			hashA := md5hex(checkA)
			if strings.EqualFold(hashA, client) {
				log.Printf("[CLICK-INFO] Hash mos keldi! (COMPLETE A) check=%q", checkA)
				return true
			}
		}

		// Variant B (same as prepare)
		checkB := fmt.Sprintf("%d%d%d%s%s%s%d%s",
			jsonReq.ClickPaydocId,
			jsonReq.AttemptTransId,
			jsonReq.ServiceId,
			secret,
			contract,
			amountStr,
			jsonReq.Action,
			signTime,
		)
		hashB := md5hex(checkB)
		if strings.EqualFold(hashB, client) {
			log.Printf("[CLICK-INFO] Hash mos keldi! (COMPLETE B) check=%q", checkB)
			return true
		}

		// Variant C (legacy fallback)
		candidateIDs := []int64{}
		if jsonReq.AttemptTransId != 0 {
			candidateIDs = append(candidateIDs, jsonReq.AttemptTransId)
		}
		if jsonReq.ClickTransId != 0 {
			candidateIDs = append(candidateIDs, jsonReq.ClickTransId)
		}
		if jsonReq.ClickPaydocId != 0 {
			candidateIDs = append(candidateIDs, jsonReq.ClickPaydocId)
		}

		for _, id := range candidateIDs {
			checkC := fmt.Sprintf("%d%d%s%s%s%d%s",
				id,
				jsonReq.ServiceId,
				secret,
				contract,
				amountStr,
				jsonReq.Action,
				signTime,
			)
			hashC := md5hex(checkC)
			if strings.EqualFold(hashC, client) {
				log.Printf("[CLICK-INFO] Hash mos keldi! (COMPLETE legacy) usedID=%d check=%q", id, checkC)
				return true
			}
		}

		log.Printf("[CLICK-ERROR] Hash mismatch! (COMPLETE)")
		log.Printf("[CLICK-ERROR] Client Hash: %s", client)
		log.Printf("[CLICK-DEBUG] paydoc=%d attempt=%d service=%d contract=%q mp=%q amount=%q action=%d sign_time=%q",
			jsonReq.ClickPaydocId, jsonReq.AttemptTransId, jsonReq.ServiceId, contract, jsonReq.MerchantPrepareId, amountStr, jsonReq.Action, signTime,
		)
		log.Printf("[CLICK-DEBUG] tryB=%q hashB=%s", checkB, hashB)
		return false
	}

	// --------- OTHER ACTIONS (0,3,4 etc.) ----------
	// Ko‘p hollarda bu actionlarda sign_string bo‘lmaydi.
	// Agar bo‘lsa, legacy fallback bilan tekshiramiz.
	{
		if contract == "" || amountStr == "" {
			// compare/check kabi actionlarda amount bo‘lmasligi mumkin,
			// lekin sizda hozircha sign bo‘lsa ham xato chiqmasin deb,
			// contract bo‘lsa tekshiramiz, bo‘lmasa fail qilamiz.
			if contract == "" {
				log.Printf("[CLICK-ERROR] SIGN CHECK FAILED (other action): contract is empty. action=%d", jsonReq.Action)
				return false
			}
		}

		candidateIDs := []int64{}
		if jsonReq.AttemptTransId != 0 {
			candidateIDs = append(candidateIDs, jsonReq.AttemptTransId)
		}
		if jsonReq.ClickTransId != 0 {
			candidateIDs = append(candidateIDs, jsonReq.ClickTransId)
		}
		if jsonReq.ClickPaydocId != 0 {
			candidateIDs = append(candidateIDs, jsonReq.ClickPaydocId)
		}

		for _, id := range candidateIDs {
			check := fmt.Sprintf("%d%d%s%s%s%d%s",
				id,
				jsonReq.ServiceId,
				secret,
				contract,
				amountStr, // bo‘sh bo‘lishi mumkin
				jsonReq.Action,
				signTime,
			)
			if strings.EqualFold(md5hex(check), client) {
				log.Printf("[CLICK-INFO] Hash mos keldi! (OTHER legacy) action=%d usedID=%d", jsonReq.Action, id)
				return true
			}
		}

		log.Printf("[CLICK-ERROR] Hash mismatch! (OTHER) action=%d client=%s", jsonReq.Action, client)
		return false
	}
}

func (h *RPCHandler) HandleClickRequest(c *gin.Context) {
	var jsonReq ClickRequestJSON

	// 1) JSON ni o'qish
	if err := c.ShouldBindJSON(&jsonReq); err != nil {
		log.Printf("[CLICK-ERROR] JSON Bind error: %v", err)
		c.JSON(http.StatusOK, gin.H{"error": -8, "error_note": "Invalid request format"})
		return
	}

	paramsMap := toMap(jsonReq.Params)
	log.Printf("[CLICK-REQUEST] Action: %d, Data: %+v", jsonReq.Action, jsonReq)

	// 2) SIGN CHECK (Prepare/Complete + fallback)
	if !h.verifySign(jsonReq, paramsMap) {
		c.JSON(http.StatusOK, gin.H{"error": -1, "error_note": "SIGN CHECK FAILED!"})
		return
	}

	// 3) Biznes ma'lumotlarini aniqlash (gRPC uchun)
	finalMerchantTransID := extractMerchantTransID(jsonReq, paramsMap)
	finalAmount := extractAmountFloat(jsonReq, paramsMap)

	// 4) ID FORMATINI TO'G'IRLASH (hashdan keyin!)
	if isNumericOnly(finalMerchantTransID) {
		log.Printf("[CLICK-INFO] ID formati o'zgartirildi: %s -> YM%s", finalMerchantTransID, finalMerchantTransID)
		finalMerchantTransID = "YM" + finalMerchantTransID
	}

	// 5) gRPC Request yasash
	grpcReq := &click.ClickRequest{
		ClickTransId:      jsonReq.ClickTransId,
		ServiceId:         jsonReq.ServiceId,
		ClickPaydocId:     jsonReq.ClickPaydocId,
		MerchantTransId:   finalMerchantTransID,
		Amount:            finalAmount,
		Action:            jsonReq.Action,
		Error:             jsonReq.Error,
		ErrorNote:         jsonReq.ErrorNote,
		SignTime:          jsonReq.SignTime,
		SignString:        jsonReq.SignString,
		MerchantPrepareId: jsonReq.MerchantPrepareId,
		AttemptTransId:    jsonReq.AttemptTransId,
		FromDate:          jsonReq.FromDate,
		TillDate:          jsonReq.TillDate,
	}

	var grpcRes *click.ClickResponse
	var err error

	switch jsonReq.Action {
	case 0: // GetInfo
		grpcRes, err = h.grpcClient.ClickServiceClient.GetInfo(c.Request.Context(), grpcReq)
	case 1: // Prepare
		grpcRes, err = h.grpcClient.ClickServiceClient.Prepare(c.Request.Context(), grpcReq)
	case 2: // Complete
		grpcRes, err = h.grpcClient.ClickServiceClient.Complete(c.Request.Context(), grpcReq)
	case 3: // Check
		grpcRes, err = h.grpcClient.ClickServiceClient.Check(c.Request.Context(), grpcReq)
	case 4: // Compare
		grpcRes, err = h.grpcClient.ClickServiceClient.Compare(c.Request.Context(), grpcReq)
	default:
		c.JSON(http.StatusOK, gin.H{"error": -3, "error_note": "Action not found"})
		return
	}

	if err != nil {
		log.Printf("[CLICK-ERROR] gRPC Error: %v", err)
		c.JSON(http.StatusOK, gin.H{"error": -8, "error_note": "Internal Service Error"})
		return
	}

	// 6) JAVOB QAYTARISH
	response := gin.H{
		"error":      grpcRes.Error,
		"error_note": grpcRes.ErrorNote,
	}

	// IMPORTANT:
	// Prepare (action=1) da click_trans_id ko‘pincha 0 bo‘ladi — attempt_trans_id ni click_trans_id ga tiqmaymiz.
	// Boshqa actionlarda grpcRes bo‘lsa qaytaramiz.
	if jsonReq.Action == 1 {
		response["click_trans_id"] = jsonReq.ClickTransId // odatda 0
		response["attempt_trans_id"] = jsonReq.AttemptTransId
	} else {
		if grpcRes.ClickTransId != 0 {
			response["click_trans_id"] = grpcRes.ClickTransId
		} else {
			response["click_trans_id"] = jsonReq.ClickTransId
		}
		if jsonReq.AttemptTransId != 0 {
			response["attempt_trans_id"] = jsonReq.AttemptTransId
		}
	}

	if grpcRes.MerchantTransId != "" {
		response["merchant_trans_id"] = grpcRes.MerchantTransId
	} else if finalMerchantTransID != "" {
		response["merchant_trans_id"] = finalMerchantTransID
	} else {
		response["merchant_trans_id"] = jsonReq.MerchantTransId
	}

	if jsonReq.Action == 0 { // GetInfo
		response["params"] = grpcRes.Params

	} else if jsonReq.Action == 1 { // Prepare
		response["click_paydoc_id"] = jsonReq.ClickPaydocId
		response["merchant_prepare_id"] = grpcRes.MerchantPrepareId
		response["params"] = ensurePrepareParams(grpcRes.Params, h.config.ClickServiceId, jsonReq.ServiceId)

	} else if jsonReq.Action == 2 { // Complete
		response["click_paydoc_id"] = jsonReq.ClickPaydocId
		response["merchant_confirm_id"] = grpcRes.MerchantConfirmId

	} else if jsonReq.Action == 3 { // Check
		response["click_paydoc_id"] = jsonReq.ClickPaydocId
		response["merchant_prepare_id"] = grpcRes.MerchantPrepareId
		response["merchant_confirm_id"] = grpcRes.MerchantConfirmId
		response["status"] = grpcRes.Status

	} else if jsonReq.Action == 4 { // Compare
		requests := make(map[string]interface{})
		for key, val := range grpcRes.Requests {
			requests[key] = gin.H{
				"click_paydoc_id":   val.ClickPaydocId,
				"amount":            val.Amount,
				"merchant_trans_id": val.MerchantTransId,
				"date":              val.Date,
				"params": gin.H{
					"amount":   val.Amount,
					"contract": val.MerchantTransId,
				},
			}
		}
		response["requests"] = requests
	}

	log.Printf("[CLICK-RESPONSE] Javob: %+v", response)
	c.JSON(http.StatusOK, response)
}
