package service

import (
	"errors"
	"net/netip"
	"time"

	"github.com/shreeram-hegde/go-url-shortener/internal/store"
)

type rateLimitterService struct {
	rateStore store.RateLimitStore
	limit     int
}

func newRateLimitterService(rs store.RateLimitStore, limit int) *rateLimitterService {
	return &rateLimitterService{
		rateStore: rs,
		limit:     limit,
	}
}

func (rs *rateLimitterService) CheckAndIncreament(ip netip.Addr, now time.Time) (bool, error) {
	user, err := rs.rateStore.GetUser(ip)

	if err != nil {
		if err == store.ErrUserNotFound {
			//create a new user of this ip and set all the values to default

			return true, nil
		}
		return false, err
	}

	if now.Add(-1 * time.Minute).After(user.WindowStart) {
		//If current time minus 1 minute is after the windowStart time then it has expired so resetting the timer and counter and returning true
		user.IP = ip
		user.WindowStart = now
		user.Counter = 1
		rs.rateStore.SaveUser(user)

		return true, nil
	}

	//counter increase and storing back is common for both
	user.Counter += 1
	rs.rateStore.SaveUser(user)

	if user.Counter >= int32(rs.limit+1) {

		//Ratelimit exceeded
		return false, errors.New("Rate Limit Exceeded")
	}

	return true, nil

}
