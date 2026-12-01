// Package remote lets GoCode on a phone or another computer (the remote)
// follow and steer the agent on a desktop (the host). A connection goes
// one way: the remote controls the host, never the reverse. A computer can
// be both, for different partners.
//
// A remote is paired once with a Magic Wormhole code the host shows: the
// two swap public keys and the host's rendezvous room. After that the remote
// finds the host on the local network, or, while the host has an agent
// working, directly after the rendezvous Worker in relay/ introduced
// them (it passes addresses, never data). Every connection is
// end-to-end encrypted and authenticated with the paired keys (Noise IK).
//
// The subpackages: wire is the messages, secure the encrypted channel,
// pair the pairing offer, rendezvous the introduction, direct the direct
// connection, host the side being controlled and client the remote's
// side.
package remote
