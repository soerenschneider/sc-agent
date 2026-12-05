package checkers

import "errors"

func SetNetworkInterface(iface string) NetworkOpts {
	return func(checker *NetworkChecker) error {
		if len(iface) == 0 {
			return errors.New("empty interface provided")
		}
		checker.iface = iface
		return nil
	}
}

func SetRequireDefaultRoute(require bool) NetworkOpts {
	return func(checker *NetworkChecker) error {
		checker.requireDefaultRoute = require
		return nil
	}
}

func SetPingGateway(ping bool) NetworkOpts {
	return func(checker *NetworkChecker) error {
		checker.pingGateway = ping
		return nil
	}
}

func SetPingPrivileged(privileged bool) NetworkOpts {
	return func(checker *NetworkChecker) error {
		checker.privileged = privileged
		return nil
	}
}

func NetworkCheckerFromMap(args map[string]any) (*NetworkChecker, error) {
	if args == nil {
		return NewNetworkChecker()
	}

	var opts []NetworkOpts
	if iface, ok := args["interface"].(string); ok {
		opts = append(opts, SetNetworkInterface(iface))
	}

	if require, ok := args["require_default_route"].(bool); ok {
		opts = append(opts, SetRequireDefaultRoute(require))
	}

	if ping, ok := args["ping_gateway"].(bool); ok {
		opts = append(opts, SetPingGateway(ping))
	}

	if privileged, ok := args["privileged"].(bool); ok {
		opts = append(opts, SetPingPrivileged(privileged))
	}

	return NewNetworkChecker(opts...)
}
