namespace go bot

struct BotCallBackRequest {
    1: string challenge;
    2: string token;
    3: string type;
}

struct BotCallBackResponse {
    1: string challenge;
}

service BotCallBackService {
    BotCallBackResponse callBack(1: BotCallBackRequest req);
}