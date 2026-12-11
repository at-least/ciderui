import type { Page } from "../spec.ts";
import { buy } from "./buy.ts";

export function buyTw(): Page {
  return { ...buy(), url: "https://www.apple.com/tw/shop/buy-iphone/iphone-18-pro" };
}
