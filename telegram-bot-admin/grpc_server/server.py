import grpc
from concurrent import futures
import logging
import datetime
import html
import gspread
from google.oauth2.service_account import Credentials

from generated import bot_admin_pb2, bot_admin_pb2_grpc
from config import settings
from google.protobuf import empty_pb2

logger = logging.getLogger(__name__)

class BotAdminService(bot_admin_pb2_grpc.BotAdminServiceServicer):
    def __init__(self, bot_instance):
        self.bot = bot_instance

    def NotifyPaymentSuccess(self, request, context):
        logger.info(f"To'lov haqida gRPC xabarnomasi keldi: {request}")
        
        # Tiyindan so'mga o'girish
        amount_in_som = int(request.amount // 100)

        # 1. Telegram guruhga xabarnoma yuborish
        try:
            self.send_telegram_notification(request, amount_in_som)
        except Exception as e:
            logger.error(f"Telegramga yuborishda xatolik: {e}")

        # 2. Google Sheets-ga yozish
        try:
            self.write_to_google_sheets(request, amount_in_som)
        except Exception as e:
            logger.error(f"Google Sheets-ga yozishda xatolik: {e}")

        return empty_pb2.Empty()

    def send_telegram_notification(self, request, amount_som):
        """Telegram guruhga chiroyli formatda xabar yuborish"""
        safe_student_name = html.escape(request.student_name)
        safe_branch_name = html.escape(request.branch_name)
        safe_group_name = html.escape(request.group_name)
        safe_contract = html.escape(request.contract_number)
        safe_account_id = html.escape(request.account_id)
        
        source_app = request.source if request.source else "Payme"
        source_icon_map = {"click": "🔵", "payme": "🟢", "nbu": "🏦"}
        source_icon = source_icon_map.get(source_app.lower(), "💳")
        
        message = (
            f"{source_icon} <b>Yangi To'lov ({source_app})!</b>\n\n"
            f"👤 <b>O'quvchi:</b> {safe_student_name}\n"
            f"🆔 <b>ID:</b> <code>{safe_account_id}</code>\n"
            f"📄 <b>Shartnoma №:</b> {safe_contract}\n"
            f"🏢 <b>Filial:</b> {safe_branch_name}\n"
            f"👨‍🏫 <b>Guruh:</b> {safe_group_name}\n"
            f"💰 <b>Summa:</b> {amount_som:,} so'm\n"
            f"⏰ <b>Vaqt:</b> {request.payment_time}"
        ).replace(',', ' ')

        target_group_id = settings.telegram_payment_group_id
        if self.bot and target_group_id:
            thread_id = request.topic_id if request.topic_id > 0 else None
            try:
                self.bot.send_message(
                    chat_id=target_group_id, 
                    text=message, 
                    parse_mode="HTML", 
                    message_thread_id=thread_id
                )
            except Exception as e:
                logger.error(f"Bot xabar yubora olmadi: {e}")

    def write_to_google_sheets(self, request, amount_som):
        """Google Sheets-ga yozish (A, C, H, I, J, K ustunlariga tegmaydi)"""
        scopes = ["https://www.googleapis.com/auth/spreadsheets"]
        creds = Credentials.from_service_account_file(settings.google_creds_file, scopes=scopes)
        client = gspread.authorize(creds)
        spreadsheet = client.open_by_key(settings.google_spreadsheet_id)

        # 1. Varaq nomini aniqlash
        branch_name = request.branch_name.strip()
        target_prefix = ""

        if branch_name == "Toshkent (SD)":
            target_prefix = "T"
        elif branch_name == "Toshkent (Uchtepa)":
            target_prefix = "Uch"
        elif branch_name == "Chirchiq":
            target_prefix = "Ch"
        elif branch_name == "Namangan":
            target_prefix = "Nm"
        elif branch_name == "Navoiy":
            target_prefix = "Nv"
        elif branch_name == "Jizzax":
            target_prefix = "J"
        elif branch_name == "Andijon":
            target_prefix = "A"
        elif branch_name == "Olmaliq":
            target_prefix = "O"
        elif branch_name == "Yakkabog'":
            target_prefix = "Ya"
        else:
            available_prefixes = [name.split('-')[0] for name in settings.google_worksheet_name_list]
            available_prefixes.sort(key=len, reverse=True)
            for prefix in available_prefixes:
                if prefix.lower() in branch_name.lower():
                    target_prefix = prefix
                    break

        target_sheet_name = f"{target_prefix}-T" if target_prefix else "Payme/Click"

        try:
            worksheet = spreadsheet.worksheet(target_sheet_name)
        except gspread.exceptions.WorksheetNotFound:
            logger.error(f"Varaq topilmadi: {target_sheet_name}")
            return

        # 2. Keyingi bo'sh qatorni topish (B ustuni bo'yicha)
        b_values = worksheet.col_values(2)
        next_row = len(b_values) + 1
        if next_row < 3: next_row = 3

        # 3. Sana formatini tayyorlash
        now = datetime.datetime.now()
        formatted_date = now.strftime("%d.%m.%Y")

        # 4. MA'LUMOTLARNI BO'LIB YOZISH (C ustunini chetlab o'tish uchun)
        
        # A) B ustuniga sanani yozamiz
        worksheet.update(f"B{next_row}", [[formatted_date]], value_input_option='USER_ENTERED')

        # B) D dan G gacha bo'lgan ustunlarga qolgan ma'lumotlarni yozamiz
        # D: Summa, E: Turi, F: Izoh, G: Shartnoma №
        main_data = [
            amount_som,                              # D ustuni
            request.source,                          # E ustuni
            f"{request.account_id} | {request.group_name}", # F ustuni
            request.contract_number                  # G ustuni
        ]
        worksheet.update(f"D{next_row}:G{next_row}", [main_data], value_input_option='USER_ENTERED')
        
        # 5. FORMATLASH: A dan K gacha shriftni to'g'rilash
        fmt_range = f"A{next_row}:K{next_row}"
        try:
            worksheet.format(fmt_range, {
                "textFormat": {
                    "fontSize": 7,
                    "bold": True
                },
                "horizontalAlignment": "CENTER",
                "verticalAlignment": "MIDDLE"
            })
        except Exception as e:
            logger.warning(f"Formatlashda xatolik: {e}")
        
        logger.info(f"To'lov {target_sheet_name} varag'iga {next_row}-qatorga (B va D:G diapazonlari) muvaffaqiyatli yozildi. C ustuni saqlandi.")

def serve(bot_instance):
    """gRPC serverni ishga tushirish"""
    server = grpc.server(futures.ThreadPoolExecutor(max_workers=10))
    bot_admin_pb2_grpc.add_BotAdminServiceServicer_to_server(BotAdminService(bot_instance), server)
    port = settings.grpc_bot_server_port
    server.add_insecure_port(f"[::]:{port}")
    server.start()
    logger.info(f"Bot gRPC serveri {port}-portda ishga tushdi.")
    server.wait_for_termination()