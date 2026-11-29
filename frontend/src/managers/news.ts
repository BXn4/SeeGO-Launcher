import {
  GetAllNews,
  GetNewsImage,
} from "../../bindings/seegolauncher/internal/services/cacheservice";
import { NewsItem } from "../../bindings/seegolauncher/internal/services/models";
import { Event } from "../utils/consts";
import { base64ToBlob } from "../utils/helper";
import { Events } from "@wailsio/runtime";
import { writable, get } from "svelte/store";

export const news = writable<NewsItem[]>([]);
export const loadingSuccess = writable<boolean | null>(null);
export const readingNews = writable<boolean | null>(null);
export const selectedNewId = writable<number>(0); // 0 latest

const styles = ["big", "medium", "medium"];

export async function initNews() {
  loadingSuccess.set(await setAllNews())

  Events.On(Event.Global.newsFeedUpdated, async (e) => {
    loadingSuccess.set(await setAllNews())
  })
}

export async function setAllNews(): Promise<boolean> {
  const allNews = (await GetAllNews()) as NewsItem[];

  if (allNews.length === 0) {
    return false;
  }

  for (const item of allNews) {
    const imageData = await GetNewsImage(item.ImageName);

    const blob = base64ToBlob(imageData);
    item.Image = blob;

    item.Content = item.Content
  }

  Events.Emit(Event.App.imagesLoaded, null)

  news.set(allNews)
  return true
}

export async function getNew(id: number): Promise<NewsItem> {
  return get(news)[id];
}

export function openNewsFeed(id: number) {
  selectedNewId.set(id);
  readingNews.set(true);
}

export function closeNewsFeed() {
  readingNews.set(false);
  selectedNewId.set(0);
}

export function GetStyle(i: number) {
  return styles[i % styles.length];
}
