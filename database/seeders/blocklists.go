package seeders

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"

	"app/models"
)

// Catalog is the public DNS fleet.
var Catalog = []models.Blocklist{
	{Name: "Spamhaus ZEN", Zone: "zen.spamhaus.org", Kind: "ip", Enabled: true, DelistURL: str("https://check.spamhaus.org/listed/?searchterm={target}")},
	{Name: "SpamCop", Zone: "bl.spamcop.net", Kind: "ip", Enabled: true, DelistURL: str("https://www.spamcop.net/w3m?action=checkblock&ip={target}")},
	{Name: "Barracuda", Zone: "b.barracudacentral.org", Kind: "ip", Enabled: true, DelistURL: str("https://www.barracudacentral.org/rbl/removal-request")},
	{Name: "PSBL", Zone: "psbl.surriel.com", Kind: "ip", Enabled: true, DelistURL: str("https://psbl.org/remove?ip={target}")},
	{Name: "0spam", Zone: "bl.0spam.org", Kind: "ip", Enabled: true, DelistURL: str("https://0spam.org/")},
	{Name: "0spam RBL", Zone: "rbl.0spam.org", Kind: "ip", Enabled: true},
	{Name: "0spam Network", Zone: "nbl.0spam.org", Kind: "ip", Enabled: true},
	{Name: "SpamEatingMonkey", Zone: "bl.spameatingmonkey.net", Kind: "ip", Enabled: true},
	{Name: "SpamEatingMonkey backscatter", Zone: "backscatter.spameatingmonkey.net", Kind: "ip", Enabled: true},
	{Name: "Backscatterer", Zone: "ips.backscatterer.org", Kind: "ip", Enabled: true},
	{Name: "UCEPROTECT Level 1", Zone: "dnsbl-1.uceprotect.net", Kind: "ip", Enabled: true},
	{Name: "UCEPROTECT Level 2", Zone: "dnsbl-2.uceprotect.net", Kind: "ip", Enabled: true},
	{Name: "UCEPROTECT Level 3", Zone: "dnsbl-3.uceprotect.net", Kind: "ip", Enabled: true},
	{Name: "Mailspike", Zone: "bl.mailspike.net", Kind: "ip", Enabled: true},
	{Name: "Mailspike Z", Zone: "z.mailspike.net", Kind: "ip", Enabled: true},
	{Name: "Mailspike reputation", Zone: "rep.mailspike.net", Kind: "ip", Enabled: true},
	{Name: "Truncate", Zone: "truncate.gbudb.net", Kind: "ip", Enabled: true},
	{Name: "LashBack", Zone: "ubl.unsubscore.com", Kind: "ip", Enabled: true},
	{Name: "Hostkarma", Zone: "black.junkemailfilter.com", Kind: "ip", Enabled: true},
	{Name: "blocklist.de", Zone: "bl.blocklist.de", Kind: "ip", Enabled: true},
	{Name: "DroneBL", Zone: "dnsbl.dronebl.org", Kind: "ip", Enabled: true},
	{Name: "JustSpam", Zone: "dnsbl.justspam.org", Kind: "ip", Enabled: true},
	{Name: "Scientific Spam", Zone: "bl.scientificspam.net", Kind: "ip", Enabled: true},
	{Name: "SpamRATS", Zone: "all.spamrats.com", Kind: "ip", Enabled: true},
	{Name: "SpamRATS Spam", Zone: "spam.spamrats.com", Kind: "ip", Enabled: true},
	{Name: "SpamRATS Dyna", Zone: "dyna.spamrats.com", Kind: "ip", Enabled: true},
	{Name: "SpamRATS NoPtr", Zone: "noptr.spamrats.com", Kind: "ip", Enabled: true},
	{Name: "Sender Score", Zone: "bl.score.senderscore.com", Kind: "ip", Enabled: true},
	{Name: "SPFBL", Zone: "dnsbl.spfbl.net", Kind: "ip", Enabled: true},
	{Name: "Anonmails", Zone: "spam.dnsbl.anonmails.de", Kind: "ip", Enabled: true},
	{Name: "Nordspam", Zone: "bl.nordspam.com", Kind: "ip", Enabled: true},
	{Name: "Cymru bogons", Zone: "bogons.cymru.com", Kind: "ip", Enabled: true},
	{Name: "DAN TOR", Zone: "tor.dan.me.uk", Kind: "ip", Enabled: true},
	{Name: "DAN TOR exit", Zone: "torexit.dan.me.uk", Kind: "ip", Enabled: true},
	{Name: "DrMX", Zone: "bl.drmx.org", Kind: "ip", Enabled: true},
	{Name: "Fabelsources", Zone: "spamsources.fabel.dk", Kind: "ip", Enabled: true},
	{Name: "HIL", Zone: "hil.habeas.com", Kind: "ip", Enabled: true},
	{Name: "IMP Spam", Zone: "spamrbl.imp.ch", Kind: "ip", Enabled: true},
	{Name: "IMP Worm", Zone: "wormrbl.imp.ch", Kind: "ip", Enabled: true},
	{Name: "InterServer", Zone: "rbl.interserver.net", Kind: "ip", Enabled: true},
	{Name: "JIPPG", Zone: "mail-abuse.blacklist.jippg.org", Kind: "ip", Enabled: true},
	{Name: "Kempt", Zone: "dnsbl.kempt.net", Kind: "ip", Enabled: true},
	{Name: "Konstant", Zone: "bl.konstant.no", Kind: "ip", Enabled: true},
	{Name: "MSRBL Phishing", Zone: "phishing.rbl.msrbl.net", Kind: "ip", Enabled: true},
	{Name: "MSRBL Spam", Zone: "spam.rbl.msrbl.net", Kind: "ip", Enabled: true},
	{Name: "Nether relays", Zone: "relays.nether.net", Kind: "ip", Enabled: true},
	{Name: "Nether unsure", Zone: "unsure.nether.net", Kind: "ip", Enabled: true},
	{Name: "NoSolicitado", Zone: "bl.nosolicitado.org", Kind: "ip", Enabled: true},
	{Name: "NoSolicitado worst", Zone: "bl.worst.nosolicitado.org", Kind: "ip", Enabled: true},
	{Name: "s5h", Zone: "all.s5h.net", Kind: "ip", Enabled: true},
	{Name: "Schulte", Zone: "rbl.schulte.org", Kind: "ip", Enabled: true},
	{Name: "Suomispam", Zone: "bl.suomispam.net", Kind: "ip", Enabled: true},
	{Name: "Swinog", Zone: "dnsrbl.swinog.ch", Kind: "ip", Enabled: true},
	{Name: "TRIUMF", Zone: "rbl2.triumf.ca", Kind: "ip", Enabled: true},
	{Name: "Woody", Zone: "blacklist.woody.ch", Kind: "ip", Enabled: true},
	{Name: "ZapBL", Zone: "dnsbl.zapbl.net", Kind: "ip", Enabled: true},
	{Name: "Polspam", Zone: "bl.rbl.polspam.pl", Kind: "ip", Enabled: true},
	{Name: "Abuse.ro", Zone: "rbl.abuse.ro", Kind: "ip", Enabled: true},
	{Name: "Tornevall", Zone: "dnsbl.tornevall.org", Kind: "ip", Enabled: true},
	{Name: "Pedantic", Zone: "spam.pedantic.org", Kind: "ip", Enabled: true},
	{Name: "Scrollout", Zone: "bl.rbl.scrolloutf1.com", Kind: "ip", Enabled: true},
	{Name: "Calivent", Zone: "dnsbl.calivent.com.pe", Kind: "ip", Enabled: true},
	{Name: "Blocked servers", Zone: "rbl.blockedservers.com", Kind: "ip", Enabled: true},
	{Name: "Blocked servers spam", Zone: "spam.rbl.blockedservers.com", Kind: "ip", Enabled: true},
	{Name: "Blocked servers netscan", Zone: "netscan.rbl.blockedservers.com", Kind: "ip", Enabled: true},
	{Name: "dnsbl.net.ua", Zone: "dnsbl.net.ua", Kind: "ip", Enabled: true},
	{Name: "Servicios", Zone: "rbl.dns-servicios.com", Kind: "ip", Enabled: true},
	{Name: "FastNet", Zone: "fnrbl.fast.net", Kind: "ip", Enabled: true},
	{Name: "MAPS", Zone: "mail-abuse.com", Kind: "ip", Enabled: true},
	{Name: "Servicesnet", Zone: "korea.services.net", Kind: "ip", Enabled: true},
	{Name: "cart00ney", Zone: "cart00ney.surriel.com", Kind: "ip", Enabled: true},
	{Name: "Spamhaus DBL", Zone: "dbl.spamhaus.org", Kind: "domain", Enabled: true, DelistURL: str("https://check.spamhaus.org/listed/?searchterm={target}")},
	{Name: "SURBL", Zone: "multi.surbl.org", Kind: "domain", Enabled: true, DelistURL: str("https://www.surbl.org/surbl-analysis")},
	{Name: "URIBL", Zone: "multi.uribl.com", Kind: "domain", Enabled: true, DelistURL: str("https://admin.uribl.com/?section=lookup")},
	{Name: "SpamEatingMonkey URI", Zone: "uribl.spameatingmonkey.net", Kind: "domain", Enabled: true},
	{Name: "0spam domain", Zone: "dbl.0spam.org", Kind: "domain", Enabled: true},
	{Name: "Suomispam domain", Zone: "dbl.suomispam.net", Kind: "domain", Enabled: true},
	{Name: "ZapBL domain", Zone: "rhsbl.zapbl.net", Kind: "domain", Enabled: true},
	{Name: "Scientific Spam domain", Zone: "rhsbl.scientificspam.net", Kind: "domain", Enabled: true},
	{Name: "Polspam domain", Zone: "rhsbl.rbl.polspam.pl", Kind: "domain", Enabled: true},
	{Name: "Swinog domain", Zone: "uribl.swinog.ch", Kind: "domain", Enabled: true},
	{Name: "Abuse.ro domain", Zone: "uribl.abuse.ro", Kind: "domain", Enabled: true},
	{Name: "Pofon URI", Zone: "uribl.pofon.foobar.hu", Kind: "domain", Enabled: true},
	{Name: "FMB", Zone: "bl.fmb.la", Kind: "domain", Enabled: true},
	{Name: "FMB short", Zone: "short.fmb.la", Kind: "domain", Enabled: true},
	{Name: "FMB NS", Zone: "nsbl.fmb.la", Kind: "domain", Enabled: true},
	{Name: "SPFBL domain", Zone: "dnsbl.spfbl.net", Kind: "domain", Enabled: true},
	{Name: "Scrollout domain", Zone: "bl.rbl.scrolloutf1.com", Kind: "domain", Enabled: true},
	{Name: "Hostkarma domain", Zone: "hostkarma.junkemailfilter.com", Kind: "domain", Enabled: true},
}

func Blocklists(ctx context.Context) error {
	linked, err := schema.HasColumn(ctx, "blocklists", "delist_url")
	if err != nil {
		return err
	}
	for _, list := range Catalog {
		exists, err := model.Query[models.Blocklist]().
			WhereEq("zone", list.Zone).
			WhereEq("kind", list.Kind).
			Exists(ctx)
		if err != nil {
			return err
		}
		if exists {
			continue
		}
		// The catalog migration inserts rows before delist_url and query_zone exist.
		// That migration runs without the application clock, so the time is read here.
		if !linked {
			now := time.Now().UTC()
			if err := db.Table("blocklists").Insert(ctx, db.Values{
				"name":       list.Name,
				"zone":       list.Zone,
				"kind":       list.Kind,
				"enabled":    list.Enabled,
				"created_at": now,
				"updated_at": now,
			}); err != nil {
				return err
			}
			continue
		}
		row := list
		if err := model.Create(ctx, &row); err != nil {
			return err
		}
	}
	return nil
}

func str(value string) *string {
	return &value
}
