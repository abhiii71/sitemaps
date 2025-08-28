package main

import (
	"fmt"
	"log"
	"math/rand"
	"os"
	"time"

	"github.com/sabloger/sitemap-generator/smg"
)

func randomURLS(service string, count int) []*smg.SitemapLoc {
	now := time.Now().UTC()
	urls := []*smg.SitemapLoc{}

	for i := 1; i <= count; i++ {
		urls = append(urls, &smg.SitemapLoc{
			Loc:        fmt.Sprintf("%s/page/%d", service, i),
			LastMod:    &now,
			ChangeFreq: smg.Daily,
			Priority:   0.9,
		})
	}
	return urls
}

func main() {
	var seed int64
	rand.NewSource(seed)
	now := time.Now().UTC()

	err := os.MkdirAll("./sitemaps/", os.ModePerm)
	if err != nil {
		log.Fatal("Unable to create sitemaps folder:", err)
	}
	// create sitemap index
	smi := smg.NewSitemapIndex(true)
	smi.SetCompress(false)
	smi.SetSitemapIndexName("sitemap_index")
	smi.SetHostname("https://example.com")
	smi.SetOutputPath("./sitemaps/")


	//service 1
	sm1 := smi.NewSitemap()
	sm1.SetName("service1_sitemap")
	sm1.SetLastMod(&now)
	for _, url := range randomURLS("service1", 5) {
		sm1.Add(url)
	}

	//service 2
	sm2 := smi.NewSitemap()
	sm2.SetName("setrvice2")
	sm2.SetLastMod(&now)
	for _, url := range randomURLS("service2", 5) {
		sm2.Add(url)
	}

	//save sitemap index and  sitemaps
	filename, err := smi.Save()
	if err != nil {
		log.Fatal("unable to save sitemap:", err)
	}
	fmt.Println("Sitemap index file generated:", filename)

	//optionally ping search engine
	smi.PingSearchEngines()
	fmt.Println("sitemaps are generated successfully in ./sitemaps/")
}
