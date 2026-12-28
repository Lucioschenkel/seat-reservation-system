# ADR-007: Hold limits

- Status: proposed
- Date: 2026-12-27

## Context

The `seat-reservation-system` needs a max hold duration (to ensure users have sufficient time to pay, but that holds don't last forever) and a cap on the number of seats each user can book (to ensure fair opportunity, the available seats should be spread out across users). While the former is relatively straightforward to implement, the latter would require a unique user identifier which won't be available until some form of authentication is in place. In the meantime, a per-hold limit can alleviate the issue.

Ticketmaster seems to treat both of these as configurable settings depending on the event. At Ingresso.com, movie tickets for a single movie session are capped to 8 per purchase (whether it prevents an additional 8-ticket purchase is unconfirmed), and while no hold time limit is visible on the screen it is in the 10 to 15-minute range (the selected seats were cleared 10-15 minutes after selection, checked by refreshing the page).

Furthermore, all ticketing websites are subject to local regulations. In Brazil, for example, a recent decree by the federal government established rules for online ticketing systems. This includes taking measures to prevent bulk purchases and ensuring adequate time to complete the payment. The decree sets no fixed hold duration in minutes and no per-buyer cap. Always refer to the official agencies' websites for the latest information on legal requirements.

**References**:

- [New decree by the Brazilian federal government affecting online ticketing sales](https://www.gov.br/mj/pt-br/assuntos/noticias/decreto-estabelece-novas-regras-para-compra-e-revenda-de-ingressos-para-eventos)
- <https://ingresso.com>
- [Ticketmaster hold duration policy](https://help.ticketmaster.co.uk/hc/en-us/articles/360006439534)
- [Moshtix advertised waiting time](https://tixsupport.moshtix.com.au/hc/en-au/articles/46379276359185-Why-is-there-a-time-limit-for-checking-out)
- [Passline customer complaint](https://www.reclameaqui.com.br/passline/pior-site-de-venda-de-ingressos-reserva-de-ingressos-com-tempo-menor-que-o-informado-e-indisponibilidade_hHG_7NOvIIZiJhmZ/)
- [Ticketmaster controversy](https://www.businessinsider.com/taylor-swift-ticket-fiasco-evidence-live-nation-ticketmaster-trial-2026-3?op=1)

## Options

### Per-hold cap

1. No cap (i.e. cap = available seats): Simple to implement. A user can submit a hold request for as many seats as desired in single request. Unfair with the other 9,999 users trying to book their seats. On the server, this has the potential of holding a lock across all 500 rows, which is certain to stall other requests due to the atomicity constraint. The delay adds up, and several users are likely to get 503s (see [ADR-006](./006-postgres-update-strategy.md)).
2. Copy what Ingresso.com does for movie tickets (8 per hold): Given that: users with tickets = total tickets / cap, only roughly ~63 out of 10,000 users would secure tickets (assuming all users request the max number of seats possible and a single hold per user).
3. A smaller per-hold cap: With per-hold cap = 2 and 500 seats available, that's roughly 250 users with seats (nearly 4x as many buyers as option 2), but users can only get 2 tickets from a single hold, and may not be able to secure tickets for more friends/acquaintances/family. Still, since there's no auth in place users could submit more than one hold. The smaller the hold size, the faster it is on the backend (again, see [ADR-006](./006-postgres-update-strategy.md)).

### Hold duration

Studied sources (Passline, Ingresso.com, and Moshtix) all either advertise or otherwise enforce a hold duration in the 10-15 minute range, so the decision needed here becomes whether to go for the lower or higher end of that range. Faster hold expiration means seats become available again quicker, but it also means a slow transaction time coming from the payment system can cause a user to lose their seats. Going for the higher end means users have more time to pay, but holds last longer and other users must wait.

## Decision

For the per-hold cap, I'm going with option 3. With a cap of 2, selling all 500 seats takes at least 250 successful holds. There are more requests in total, but these are smaller and block fewer others. In terms of the hold duration, I'm choosing 10 minutes as an initial value, to align with the lower end of the advertised/enforced hold times of similar platforms. A payment webhook arriving _after_ the hold has expired is deferred to the payment system implementation (e.g. revert transaction, or check if hold could be fulfilled now). In terms of how these two settings are configured in the app, they should be loaded from environment variables so that they can be updated without requiring a rebuild. Later on, I might want to move those settings to a database and have them be dynamic, per-event values, but that would be subject of another ADR.

## Consequences

- Overlapping requests for seats is still likely to happen for the best available seats. A k6 run (<https://github.com/Lucioschenkel/seat-reservation-system/issues/16>) measures how many holds overlap and how the system behaves under load.
- Due to the per-hold cap, users are likely to issue requests from multiple clients and may re-submit a request. Be ready to handle that on both the client and server.
- Each hold stores its own `expires_at` field, so updating the environment variable only affects new holds
- A group of four needs to place two holds. This means they might end up with zero, two, or four seats and they may or may not be next to each other. This is an accepted risk at this stage.

## Results and Lessons Learned

- While the application business logic can seem like a simple topic, unsatisfied customers and unclear communication can lead to turmoil and legal consequences.
