package seeders

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"

	"app/catalog"
	"app/models"
)

// Catalog is the public DNS fleet.
var Catalog = []models.Blocklist{
	{Name: "Spamhaus ZEN", Zone: "zen.spamhaus.org", Kind: "ipv4", Enabled: true, DelistURL: str("https://check.spamhaus.org/listed/?searchterm={target}")},
	{Name: "SpamCop", Zone: "bl.spamcop.net", Kind: "ipv4", Enabled: true, DelistURL: str("https://www.spamcop.net/w3m?action=checkblock&ip={target}")},
	{Name: "Barracuda", Zone: "b.barracudacentral.org", Kind: "ipv4", Enabled: true, DelistURL: str("https://www.barracudacentral.org/rbl/removal-request")},
	{Name: "PSBL", Zone: "psbl.surriel.com", Kind: "ipv4", Enabled: true, DelistURL: str("https://psbl.org/remove?ip={target}")},
	{Name: "0spam", Zone: "bl.0spam.org", Kind: "ipv4", Enabled: true, DelistURL: str("https://0spam.org/check?ip={target}")},
	{Name: "0spam RBL", Zone: "rbl.0spam.org", Kind: "ipv4", Enabled: true, DelistURL: str("https://0spam.org/check?ip={target}")},
	{Name: "0spam Network", Zone: "nbl.0spam.org", Kind: "ipv4", Enabled: true, DelistURL: str("https://0spam.org/check?ip={target}")},
	{Name: "SpamEatingMonkey", Zone: "bl.spameatingmonkey.net", Kind: "ipv4", Enabled: true, DelistURL: str("https://spameatingmonkey.com/remove")},
	{Name: "SpamEatingMonkey backscatter", Zone: "backscatter.spameatingmonkey.net", Kind: "ipv4", Enabled: true, DelistURL: str("https://spameatingmonkey.com/remove")},
	{Name: "UCEPROTECT Level 1", Zone: "dnsbl-1.uceprotect.net", Kind: "ipv4", Enabled: true, DelistURL: str("https://www.uceprotect.net/en/rblcheck.php?ipr={target}")},
	{Name: "UCEPROTECT Level 2", Zone: "dnsbl-2.uceprotect.net", Kind: "ipv4", Enabled: true, DelistURL: str("https://www.uceprotect.net/en/rblcheck.php?ipr={target}")},
	{Name: "UCEPROTECT Level 3", Zone: "dnsbl-3.uceprotect.net", Kind: "ipv4", Enabled: true, DelistURL: str("https://www.uceprotect.net/en/rblcheck.php?ipr={target}")},
	{Name: "Mailspike", Zone: "bl.mailspike.net", Kind: "ipv4", Enabled: true, DelistURL: str("https://mailspike.io/ip_verify")},
	{Name: "Mailspike Z", Zone: "z.mailspike.net", Kind: "ipv4", Enabled: true, DelistURL: str("https://mailspike.io/ip_verify")},
	{Name: "Mailspike reputation", Zone: "rep.mailspike.net", Kind: "ipv4", Enabled: true, DelistURL: str("https://mailspike.io/ip_verify")},
	{Name: "Truncate", Zone: "truncate.gbudb.net", Kind: "ipv4", Enabled: true, DelistURL: str("https://www.gbudb.com/truncate/how-ips-are-removed.jsp")},
	{Name: "LashBack", Zone: "ubl.unsubscore.com", Kind: "ipv4", Enabled: true, DelistURL: str("https://blacklist.lashback.com/")},
	{Name: "Hostkarma", Zone: "black.junkemailfilter.com", Kind: "ipv4", Enabled: true, DelistURL: str("https://ipadmin.junkemailfilter.com/remove.php?ip={target}")},
	{Name: "blocklist.de", Zone: "bl.blocklist.de", Kind: "ipv4", Enabled: true, DelistURL: str("https://www.blocklist.de/en/delist.html?ip={target}")},
	{Name: "DroneBL", Zone: "dnsbl.dronebl.org", Kind: "ipv4", Enabled: true, DelistURL: str("https://dronebl.org/lookup?ip={target}")},
	{Name: "JustSpam", Zone: "dnsbl.justspam.org", Kind: "ipv4", Enabled: true, DelistURL: str("https://www.justspam.org/check-an-ip")},
	{Name: "Scientific Spam", Zone: "bl.scientificspam.net", Kind: "ipv4", Enabled: true, DelistURL: str("https://www.scientificspam.net/?page_id=10")},
	{Name: "SpamRATS", Zone: "all.spamrats.com", Kind: "ipv4", Enabled: false, DelistURL: str("https://www.spamrats.com/removal.php")},
	{Name: "Sender Score", Zone: "bl.score.senderscore.com", Kind: "ipv4", Enabled: true, DelistURL: str("https://senderscore.org/act/blocklist-remover/")},
	{Name: "SPFBL", Zone: "dnsbl.spfbl.net", Kind: "ipv4", Enabled: true, DelistURL: str("https://spfbl.net/en/delist/")},
	{Name: "Anonmails", Zone: "spam.dnsbl.anonmails.de", Kind: "ipv4", Enabled: true, DelistURL: str("https://www.anonmails.de/en/blacklist")},
	{Name: "Nordspam", Zone: "bl.nordspam.com", Kind: "ipv4", Enabled: true, DelistURL: str("https://www.nordspam.com/delist/")},
	{Name: "Cymru bogons", Zone: "bogons.cymru.com", Kind: "ipv4", Enabled: true, DelistURL: str("https://www.team-cymru.com/bogon-reference-dns")},
	{Name: "DAN TOR", Zone: "tor.dan.me.uk", Kind: "ipv4", Enabled: true, DelistURL: str("https://www.dan.me.uk/dnsbl")},
	{Name: "DAN TOR exit", Zone: "torexit.dan.me.uk", Kind: "ipv4", Enabled: true, DelistURL: str("https://www.dan.me.uk/dnsbl")},
	{Name: "DrMX", Zone: "bl.drmx.org", Kind: "ipv4", Enabled: true, DelistURL: str("https://www.drmx.org/index.php?id={target}")},
	{Name: "Fabelsources", Zone: "spamsources.fabel.dk", Kind: "ipv4", Enabled: true, DelistURL: str("https://www.spamsources.fabel.dk/delist")},
	{Name: "HIL", Zone: "hil.habeas.com", Kind: "ipv4", Enabled: true},
	{Name: "IMP Spam", Zone: "spamrbl.imp.ch", Kind: "ipv4", Enabled: true, DelistURL: str("https://antispam.imp.ch/")},
	{Name: "IMP Worm", Zone: "wormrbl.imp.ch", Kind: "ipv4", Enabled: true, DelistURL: str("https://antispam.imp.ch/")},
	{Name: "InterServer", Zone: "rbl.interserver.net", Kind: "ipv4", Enabled: true, DelistURL: str("https://rbldata.interserver.net/ip.php?ip={target}")},
	{Name: "JIPPG", Zone: "mail-abuse.blacklist.jippg.org", Kind: "ipv4", Enabled: true, DelistURL: str("https://blacklist.jippg.org/cgi-local/query.cgi?query={target}")},
	{Name: "Kempt", Zone: "dnsbl.kempt.net", Kind: "ipv4", Enabled: true, DelistURL: str("https://www.kempt.net/spam-policy.html")},
	{Name: "Konstant", Zone: "bl.konstant.no", Kind: "ipv4", Enabled: true},
	{Name: "MSRBL Phishing", Zone: "phishing.rbl.msrbl.net", Kind: "ipv4", Enabled: true, DelistURL: str("https://www.msrbl.com/faq")},
	{Name: "MSRBL Spam", Zone: "spam.rbl.msrbl.net", Kind: "ipv4", Enabled: true, DelistURL: str("https://www.msrbl.com/faq")},
	{Name: "Nether relays", Zone: "relays.nether.net", Kind: "ipv4", Enabled: true},
	{Name: "Nether unsure", Zone: "unsure.nether.net", Kind: "ipv4", Enabled: true},
	{Name: "NoSolicitado", Zone: "bl.nosolicitado.org", Kind: "ipv4", Enabled: true, DelistURL: str("https://www.nosolicitado.org/")},
	{Name: "NoSolicitado worst", Zone: "bl.worst.nosolicitado.org", Kind: "ipv4", Enabled: true, DelistURL: str("https://www.nosolicitado.org/")},
	{Name: "s5h", Zone: "all.s5h.net", Kind: "ipv4", Enabled: true, DelistURL: str("https://www.usenix.org.uk/content/rbl.html")},
	{Name: "Schulte", Zone: "rbl.schulte.org", Kind: "ipv4", Enabled: true, DelistURL: str("https://rbl.schulte.org/search.cgi?key={target}")},
	{Name: "Suomispam", Zone: "bl.suomispam.net", Kind: "ipv4", Enabled: true, DelistURL: str("https://suomispam.net/#!lookup/{target}")},
	{Name: "Swinog", Zone: "dnsrbl.swinog.ch", Kind: "ipv4", Enabled: true, DelistURL: str("https://antispam.imp.ch/")},
	{Name: "TRIUMF", Zone: "rbl2.triumf.ca", Kind: "ipv4", Enabled: true},
	{Name: "Woody", Zone: "blacklist.woody.ch", Kind: "ipv4", Enabled: true, DelistURL: str("https://blacklist.woody.ch/rblcheck.php3")},
	{Name: "ZapBL", Zone: "dnsbl.zapbl.net", Kind: "ipv4", Enabled: true, DelistURL: str("https://www.zapbl.net/lookup?ip={target}")},
	{Name: "Polspam", Zone: "bl.rbl.polspam.pl", Kind: "ipv4", Enabled: true, DelistURL: str("https://polspam.com/dlst.php")},
	{Name: "Abuse.ro", Zone: "rbl.abuse.ro", Kind: "ipv4", Enabled: true, DelistURL: str("https://rbl.abuse.ro/index.php?q={target}")},
	{Name: "Tornevall", Zone: "dnsbl.tornevall.org", Kind: "ipv4", Enabled: true, DelistURL: str("https://www.tornevall.net/removal/")},
	{Name: "Pedantic", Zone: "spam.pedantic.org", Kind: "ipv4", Enabled: true, DelistURL: str("https://www.pedantic.org/")},
	{Name: "Scrollout", Zone: "bl.rbl.scrolloutf1.com", Kind: "ipv4", Enabled: true},
	{Name: "Calivent", Zone: "dnsbl.calivent.com.pe", Kind: "ipv4", Enabled: true, DelistURL: str("https://dnsbl.calivent.com.pe/")},
	{Name: "Blocked servers", Zone: "rbl.blockedservers.com", Kind: "ipv4", Enabled: true, DelistURL: str("https://www.blockedservers.com/")},
	{Name: "Blocked servers spam", Zone: "spam.rbl.blockedservers.com", Kind: "ipv4", Enabled: true, DelistURL: str("https://www.blockedservers.com/")},
	{Name: "Blocked servers netscan", Zone: "netscan.rbl.blockedservers.com", Kind: "ipv4", Enabled: true, DelistURL: str("https://www.blockedservers.com/")},
	{Name: "dnsbl.net.ua", Zone: "dnsbl.net.ua", Kind: "ipv4", Enabled: true},
	{Name: "Servicios", Zone: "rbl.dns-servicios.com", Kind: "ipv4", Enabled: true},
	{Name: "FastNet", Zone: "fnrbl.fast.net", Kind: "ipv4", Enabled: true},
	{Name: "MAPS", Zone: "mail-abuse.com", Kind: "ipv4", Enabled: true, DelistURL: str("https://servicecentral.trendmicro.com/en-us/ers/ip-lookup/")},
	{Name: "Servicesnet", Zone: "korea.services.net", Kind: "ipv4", Enabled: true},
	{Name: "cart00ney", Zone: "cart00ney.surriel.com", Kind: "ipv4", Enabled: true, DelistURL: str("https://cart00ney.surriel.com/")},
	{Name: "Invaluement SIP", Zone: "sip.invaluement.com", Kind: "ipv4", Enabled: false, DelistURL: str("https://www.invaluement.com/removal/")},
	{Name: "Invaluement SIP/24", Zone: "sip24.invaluement.com", Kind: "ipv4", Enabled: false, DelistURL: str("https://www.invaluement.com/removal/")},
	{Name: "Abusix Spam", Zone: "black.mail.abusix.zone", Kind: "ipv4", Enabled: false, DelistURL: str("https://lookup.abusix.com/search?q={target}")},
	{Name: "Abusix Exploit", Zone: "exploit.mail.abusix.zone", Kind: "ipv4", Enabled: false, DelistURL: str("https://lookup.abusix.com/search?q={target}")},
	{Name: "Abusix Policy", Zone: "dynamic.mail.abusix.zone", Kind: "ipv4", Enabled: false, DelistURL: str("https://lookup.abusix.com/search?q={target}")},
	{Name: "Abusix Auth", Zone: "authbl.mail.abusix.zone", Kind: "ipv4", Enabled: false, DelistURL: str("https://lookup.abusix.com/search?q={target}")},
	{Name: "Spamhaus ZEN IPv6", Zone: "zen.spamhaus.org", Kind: "ipv6", Enabled: true, DelistURL: str("https://check.spamhaus.org/listed/?searchterm={target}")},
	{Name: "DroneBL IPv6", Zone: "dnsbl.dronebl.org", Kind: "ipv6", Enabled: true, DelistURL: str("https://dronebl.org/lookup?ip={target}")},
	{Name: "SPFBL IPv6", Zone: "dnsbl.spfbl.net", Kind: "ipv6", Enabled: true, DelistURL: str("https://spfbl.net/en/delist/")},
	{Name: "s5h IPv6", Zone: "all.s5h.net", Kind: "ipv6", Enabled: true, DelistURL: str("https://www.usenix.org.uk/content/rbl.html")},
	{Name: "Abusix Spam IPv6", Zone: "black.mail.abusix.zone", Kind: "ipv6", Enabled: false, DelistURL: str("https://lookup.abusix.com/search?q={target}")},
	{Name: "Abusix Exploit IPv6", Zone: "exploit.mail.abusix.zone", Kind: "ipv6", Enabled: false, DelistURL: str("https://lookup.abusix.com/search?q={target}")},
	{Name: "Abusix Auth IPv6", Zone: "authbl.mail.abusix.zone", Kind: "ipv6", Enabled: false, DelistURL: str("https://lookup.abusix.com/search?q={target}")},
	{Name: "Spamhaus DBL", Zone: "dbl.spamhaus.org", Kind: "domain", Enabled: true, DelistURL: str("https://check.spamhaus.org/listed/?searchterm={target}")},
	{Name: "SURBL", Zone: "multi.surbl.org", Kind: "domain", Enabled: true, DelistURL: str("https://www.surbl.org/surbl-analysis")},
	{Name: "URIBL", Zone: "multi.uribl.com", Kind: "domain", Enabled: true, DelistURL: str("https://admin.uribl.com/?section=lookup")},
	{Name: "SpamEatingMonkey URI", Zone: "uribl.spameatingmonkey.net", Kind: "domain", Enabled: true, DelistURL: str("https://spameatingmonkey.com/remove")},
	{Name: "0spam domain", Zone: "dbl.0spam.org", Kind: "domain", Enabled: true, DelistURL: str("https://0spam.org/check?ip={target}")},
	{Name: "Suomispam domain", Zone: "dbl.suomispam.net", Kind: "domain", Enabled: true, DelistURL: str("https://suomispam.net/#!lookup/{target}")},
	{Name: "ZapBL domain", Zone: "rhsbl.zapbl.net", Kind: "domain", Enabled: true, DelistURL: str("https://www.zapbl.net/lookup?domain={target}")},
	{Name: "Scientific Spam domain", Zone: "rhsbl.scientificspam.net", Kind: "domain", Enabled: true, DelistURL: str("https://www.scientificspam.net/?page_id=10")},
	{Name: "Polspam domain", Zone: "rhsbl.rbl.polspam.pl", Kind: "domain", Enabled: true, DelistURL: str("https://polspam.com/dlst.php")},
	{Name: "Swinog domain", Zone: "uribl.swinog.ch", Kind: "domain", Enabled: true, DelistURL: str("https://antispam.imp.ch/")},
	{Name: "Abuse.ro domain", Zone: "uribl.abuse.ro", Kind: "domain", Enabled: true, DelistURL: str("https://rbl.abuse.ro/index.php?q={target}")},
	{Name: "Pofon URI", Zone: "uribl.pofon.foobar.hu", Kind: "domain", Enabled: true, DelistURL: str("https://rbl.foobar.hu/")},
	{Name: "FMB", Zone: "bl.fmb.la", Kind: "domain", Enabled: true, DelistURL: str("https://fmb.la/lookup?q={target}")},
	{Name: "FMB short", Zone: "short.fmb.la", Kind: "domain", Enabled: true, DelistURL: str("https://fmb.la/lookup?q={target}")},
	{Name: "FMB NS", Zone: "nsbl.fmb.la", Kind: "domain", Enabled: true, DelistURL: str("https://fmb.la/lookup?q={target}")},
	{Name: "SPFBL domain", Zone: "dnsbl.spfbl.net", Kind: "domain", Enabled: true, DelistURL: str("https://spfbl.net/en/delist/")},
	{Name: "Scrollout domain", Zone: "bl.rbl.scrolloutf1.com", Kind: "domain", Enabled: true},
	{Name: "Hostkarma domain", Zone: "hostkarma.junkemailfilter.com", Kind: "domain", Enabled: true, DelistURL: str("https://ipadmin.junkemailfilter.com/remove.php?ip={target}")},
	{Name: "Invaluement URI", Zone: "uri.invaluement.com", Kind: "domain", Enabled: false, DelistURL: str("https://www.invaluement.com/removal/")},
	{Name: "Abusix Domain", Zone: "dblack.mail.abusix.zone", Kind: "domain", Enabled: false, DelistURL: str("https://lookup.abusix.com/search?q={target}")},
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
			if linked {
				hasTestTarget, err := schema.HasColumn(ctx, "blocklists", "test_target")
				if err != nil {
					return err
				}
				if hasTestTarget {
					stored, err := model.Query[models.Blocklist]().
						WhereEq("zone", list.Zone).
						WhereEq("kind", list.Kind).
						First(ctx)
					if err != nil {
						return err
					}
					want := catalog.RepairTestTarget(stored.Zone, stored.Kind, stored.TestTarget)
					if want != stored.TestTarget {
						if err := model.Update(ctx, &stored, db.Values{"test_target": want}); err != nil {
							return err
						}
					}
				}
			}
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
		row.TestTarget = catalog.DefaultTestTarget(list.Zone, list.Kind)
		if err := model.Create(ctx, &row); err != nil {
			return err
		}
	}
	return nil
}

func str(value string) *string {
	return &value
}
