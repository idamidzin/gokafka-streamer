package handler

import "log"

func HandleMessage(topic string, key string, value string) {
	log.Printf("[CLAIMED MESSAGE] topic:%s key:%s value:%s", topic, key, value)
}
