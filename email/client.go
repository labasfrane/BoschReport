package email

import (
	"boschreport/config"
	"crypto/tls"
	"fmt"

	"github.com/emersion/go-imap"
	"github.com/emersion/go-imap/client"
)

func FetchCSVAttachment(cfg config.Config) error {
	addr := fmt.Sprintf("%s:%d", cfg.IMAPHost, cfg.IMAPPort)
	c, err := client.Dial(addr)
	if err != nil {
		fmt.Println("Error:", err)
		return err
	}
	defer c.Logout()

	tlsConfig := &tls.Config{ServerName: cfg.IMAPHost}
	if err := c.StartTLS(tlsConfig); err != nil {
		fmt.Println("Error:", err)
		return err
	}

	fmt.Println("TLS started")
	// err = c.StartTLS(nil)
	// if err != nil {
	// 	fmt.Println("Error:", err)
	// 	return err
	// }

	err = c.Login(cfg.Username, cfg.Password)
	if err != nil {
		fmt.Println("Error:", err)
		return err
	}
	//msg := fmt.Sprintf("Connected and logged in as %s", cfg.Username)
	//fmt.Println(msg)

	// Otvori INBOX
	_, err = c.Select("INBOX", true)
	if err != nil {
		fmt.Println("Error:", err)
		return err
	}
	criteria := imap.NewSearchCriteria()
	criteria.Header.Add("From", cfg.SenderFilter)
	criteria.Header.Add("Subject", cfg.SubjectFilter)

	ids, err := c.Search(criteria)
	if err != nil {
		fmt.Println("Error:", err)
		return err
	}

	errmsg := fmt.Errorf("Nije pronađen ni jedan e-mail od %s, sa Subjectom: %s", cfg.SenderFilter, cfg.SubjectFilter)

	if len(ids) == 0 {
		fmt.Println(errmsg)
		return errmsg
	}

	fmt.Println("Found", len(ids), "matching emails")

	// način na koji dohvatim zadnji e-mail prema kriterijima od iznad
	seqNum := ids[len(ids)-1]
	seqSet := new(imap.SeqSet)
	seqSet.AddNum(seqNum)

	messages := make(chan *imap.Message, 1) // pipe s 1 msg
	done := make(chan error, 1)

	section := &imap.BodySectionName{}
	go func() {
		done <- c.Fetch(seqSet, []imap.FetchItem{imap.FetchEnvelope, section.FetchItem()}, messages)
	}()

	msg := <-messages

	if err := <-done; err != nil {
		fmt.Println("Error:", err)
		return err
	}
	fmt.Println("Subject:", msg.Envelope.Subject)

	return ExtractCSV(msg, section, cfg.OutputPath)
}
